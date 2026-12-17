package registry_usecase

import (
	"context"
	"encoding/json"

	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

func (u *Usecase) inTx(ctx context.Context, fn func(*sqlc.Queries) error) error {
	tx, err := u.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(u.q.WithTx(tx)); err != nil {
		return err
	}
	return tx.Commit()
}

func writeAudit(ctx context.Context, q *sqlc.Queries, actor Actor, action, resource string, before, after any) error {
	oldValue, err := toJSON(before)
	if err != nil {
		return err
	}
	newValue, err := toJSON(after)
	if err != nil {
		return err
	}
	return q.LogRegistry(ctx, sqlc.LogRegistryParams{
		Action: action, Resource: resource, OldValue: oldValue, NewValue: newValue,
		IpAddress: utils.NullText(actor.IP), ActorID: actor.ID,
	})
}

func toJSON(value any) (string, error) {
	if value == nil {
		return "", nil
	}
	raw, err := json.Marshal(value)
	return string(raw), err
}