package registry_usecase

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

func registerAll(ctx context.Context, q *sqlc.Queries, in RegisterInput) ([]sqlc.Permission, error) {
	if err := validateEntries(ctx, q, in); err != nil {
		return nil, err
	}
	out := make([]sqlc.Permission, 0, len(in.Entries))
	slugs := make([]string, 0, len(in.Entries))
	for _, entry := range in.Entries {
		permission, err := insertPermission(ctx, q, in, entry)
		if err != nil {
			return nil, err
		}
		out, slugs = append(out, permission), append(slugs, permission.Code)
	}
	after := map[string]any{"module": in.Module, "slugs": slugs}
	return out, writeAudit(ctx, q, in.Actor, "PERMISSION_REGISTERED", "permissions", nil, after)
}

func insertPermission(ctx context.Context, q *sqlc.Queries, in RegisterInput, e Entry) (sqlc.Permission, error) {
	approved, err := ensureAction(ctx, q, in.Module, e)
	if err != nil {
		return sqlc.Permission{}, err
	}
	status, reviewer := initialStatus(in.IsSuper, approved, in.Actor.ID)
	return q.CreatePermission(ctx, sqlc.CreatePermissionParams{
		Code: e.Slug, Name: strings.TrimSpace(e.Name), Description: strings.TrimSpace(e.Description),
		DomainCode: e.Domain, ActionCode: actionOf(e.Slug), ModuleCode: in.Module,
		Status: status, ReviewedBy: reviewer,
	})
}

func ensureAction(ctx context.Context, q *sqlc.Queries, module string, e Entry) (bool, error) {
	code := actionOf(e.Slug)
	if isStandardAction(code) {
		return true, nil
	}
	action, err := q.GetAction(ctx, code)
	if !errors.Is(err, sql.ErrNoRows) {
		return action.Status == sqlc.ReviewStatusApproved, err
	}
	description := strings.TrimSpace(e.ActionDescription)
	if description == "" {
		description = "Diusulkan lewat registrasi hak akses"
	}
	return false, q.CreatePendingAction(ctx, sqlc.CreatePendingActionParams{
		Code: code, Description: description, ModuleCode: module,
	})
}