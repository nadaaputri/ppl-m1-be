package registry_usecase

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

type UpdateInput struct {
	Slug, Name, Description, Module string
	IsSuper                         bool
	Actor                           Actor
}

func (u *Usecase) UpdatePermission(ctx context.Context, in UpdateInput) (row sqlc.ListRegistryPermissionsRow, err error) {
	err = u.inTx(ctx, func(q *sqlc.Queries) (err error) {
		row, err = changeText(ctx, q, in)
		return err
	})
	return row, err
}

func changeText(ctx context.Context, q *sqlc.Queries, in UpdateInput) (sqlc.ListRegistryPermissionsRow, error) {
	before, err := q.GetPermission(ctx, in.Slug)
	if errors.Is(err, sql.ErrNoRows) {
		return sqlc.ListRegistryPermissionsRow{}, ErrPermissionNotFound
	}
	if err != nil {
		return sqlc.ListRegistryPermissionsRow{}, err
	}
	if !in.IsSuper && before.ModuleCode != in.Module {
		return sqlc.ListRegistryPermissionsRow{}, ErrNotOwner
	}
	if err := textError(in.Name, in.Description); err != nil {
		return sqlc.ListRegistryPermissionsRow{}, err
	}
	return saveText(ctx, q, in, before)
}

func saveText(ctx context.Context, q *sqlc.Queries, in UpdateInput, before sqlc.Permission) (sqlc.ListRegistryPermissionsRow, error) {
	updated, err := q.UpdatePermissionText(ctx, sqlc.UpdatePermissionTextParams{
		Code: in.Slug, Name: strings.TrimSpace(in.Name), Description: strings.TrimSpace(in.Description),
	})
	if err != nil {
		return sqlc.ListRegistryPermissionsRow{}, err
	}
	row := sqlc.ListRegistryPermissionsRow(updated)
	old := map[string]any{"slug": in.Slug, "name": before.Name, "description": before.Description}
	now := map[string]any{"slug": in.Slug, "name": row.Name, "description": row.Description}
	return row, writeAudit(ctx, q, in.Actor, "PERMISSION_UPDATED", "permissions", old, now)
}

func textError(name, description string) error {
	if err := nameError(name); err != nil {
		return err
	}
	return descriptionError(description)
}

func descriptionError(description string) error {
	length := utf8.RuneCountInString(strings.TrimSpace(description))
	if length == 0 || length > 255 {
		return &FieldError{"description", "Deskripsi wajib diisi, maksimal 255 karakter"}
	}
	return nil
}