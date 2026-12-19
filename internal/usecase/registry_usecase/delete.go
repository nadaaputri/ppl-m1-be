package registry_usecase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

var ErrNotOwner = errors.New("hak akses bukan milik modul ini")

type InUseError struct{ Count int32 }

func (e *InUseError) Error() string {
	return fmt.Sprintf("Hak akses masih dipakai %d peran atau divisi", e.Count)
}

type DeleteInput struct {
	Slug, Module string
	IsSuper      bool
	Actor        Actor
}

func (u *Usecase) DeletePermission(ctx context.Context, in DeleteInput) error {
	return u.inTx(ctx, func(q *sqlc.Queries) error {
		p, err := q.GetPermission(ctx, in.Slug)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrPermissionNotFound
		}
		if err != nil {
			return err
		}
		if !in.IsSuper && p.ModuleCode != in.Module {
			return ErrNotOwner
		}
		return removePermission(ctx, q, p, in.Actor)
	})
}

func removePermission(ctx context.Context, q *sqlc.Queries, p sqlc.Permission, actor Actor) error {
	used, err := q.CountPermissionUsage(ctx, p.Code)
	if err != nil {
		return err
	}
	if used > 0 {
		return &InUseError{Count: used}
	}
	if err := q.DeletePermission(ctx, p.Code); err != nil {
		return err
	}
	before := map[string]any{"slug": p.Code, "name": p.Name, "module": p.ModuleCode, "status": p.Status}
	return writeAudit(ctx, q, actor, "PERMISSION_DELETED", "permissions", before, nil)
}