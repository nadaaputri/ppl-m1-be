package registry_usecase

import (
	"context"
	"database/sql"
	"errors"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

func (u *Usecase) ReviewPermission(ctx context.Context, slug string, status sqlc.ReviewStatus, actor Actor) error {
	return u.inTx(ctx, func(q *sqlc.Queries) error {
		permission, err := q.GetPermission(ctx, slug)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrPermissionNotFound
		}
		if err != nil {
			return err
		}
		if permission.Status != sqlc.ReviewStatusPending {
			return ErrAlreadyReviewed
		}
		if err := checkApprovable(ctx, q, permission.ActionCode, status); err != nil {
			return err
		}
		return savePermissionReview(ctx, q, slug, status, actor)
	})
}

func checkApprovable(ctx context.Context, q *sqlc.Queries, code string, status sqlc.ReviewStatus) error {
	if status != sqlc.ReviewStatusApproved || isStandardAction(code) {
		return nil
	}
	action, err := q.GetAction(ctx, code)
	if err != nil {
		return err
	}
	if action.Status != sqlc.ReviewStatusApproved {
		return ErrActionNotApproved
	}
	return nil
}

func savePermissionReview(ctx context.Context, q *sqlc.Queries, slug string, status sqlc.ReviewStatus, actor Actor) error {
	err := q.ReviewPermission(ctx, sqlc.ReviewPermissionParams{Code: slug, Status: status, ReviewedBy: actor.ID})
	if err != nil {
		return err
	}
	return writeAudit(ctx, q, actor, "PERMISSION_REVIEWED", "permissions",
		map[string]any{"slug": slug, "status": "pending"},
		map[string]any{"slug": slug, "status": status})
}