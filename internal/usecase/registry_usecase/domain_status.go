package registry_usecase

import (
	"context"
	"database/sql"
	"errors"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

var ErrDomainNotFound = errors.New("domain tidak ditemukan")

type DomainStatusInput struct {
	Code   string
	Status sqlc.DomainStatus
	Actor  Actor
}

func (u *Usecase) SetDomainStatus(ctx context.Context, in DomainStatusInput) error {
	return u.inTx(ctx, func(q *sqlc.Queries) error {
		domain, err := q.GetDomain(ctx, in.Code)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrDomainNotFound
		}
		if err != nil {
			return err
		}
		if err := q.SetDomainStatus(ctx, sqlc.SetDomainStatusParams{Code: in.Code, Status: in.Status}); err != nil {
			return err
		}
		old := map[string]any{"code": in.Code, "status": domain.Status}
		now := map[string]any{"code": in.Code, "status": in.Status}
		return writeAudit(ctx, q, in.Actor, "PERMISSION_DOMAIN_STATUS_CHANGED", "permission_domains", old, now)
	})
}