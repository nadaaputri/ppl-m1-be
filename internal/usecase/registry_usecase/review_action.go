package registry_usecase

import (
	"context"
	"database/sql"
	"errors"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

func (u *Usecase) ReviewAction(ctx context.Context, code string, status sqlc.ReviewStatus, actor Actor) error {
	return u.inTx(ctx, func(q *sqlc.Queries) error {
		action, err := q.GetAction(ctx, code)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrActionNotFound
		}
		if err != nil {
			return err
		}
		if action.Status != sqlc.ReviewStatusPending {
			return ErrAlreadyReviewed
		}
		return saveActionReview(ctx, q, code, status, actor)
	})
}

func saveActionReview(ctx context.Context, q *sqlc.Queries, code string, status sqlc.ReviewStatus, actor Actor) error {
	err := q.ReviewAction(ctx, sqlc.ReviewActionParams{Code: code, Status: status, ReviewedBy: actor.ID})
	if err != nil {
		return err
	}
	if status == sqlc.ReviewStatusRejected {
		params := sqlc.RejectPermissionsByActionParams{ActionCode: code, ReviewedBy: actor.ID}
		if err := q.RejectPermissionsByAction(ctx, params); err != nil {
			return err
		}
	}
	return writeAudit(ctx, q, actor, "PERMISSION_ACTION_REVIEWED", "permission_actions",
		map[string]any{"code": code, "status": "pending"},
		map[string]any{"code": code, "status": status})
}