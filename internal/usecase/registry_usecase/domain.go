package registry_usecase

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

func (u *Usecase) CreateDomain(ctx context.Context, in DomainInput) (sqlc.PermissionDomain, error) {
	if err := u.checkDomain(ctx, in); err != nil {
		return sqlc.PermissionDomain{}, err
	}
	var domain sqlc.PermissionDomain
	err := u.inTx(ctx, func(q *sqlc.Queries) (err error) {
		domain, err = insertDomain(ctx, q, in)
		return err
	})
	if utils.IsUniqueViolation(err) {
		err = &FieldError{"code", "Domain sudah dipakai atau modul sudah punya domain"}
	}
	return domain, err
}

func (u *Usecase) checkDomain(ctx context.Context, in DomainInput) error {
	if err := errors.Join(domainCodeError(in.Code), nameError(in.Name)); err != nil {
		return err
	}
	_, err := u.q.GetModule(ctx, in.Module)
	if errors.Is(err, sql.ErrNoRows) {
		return &FieldError{"module", "Modul belum terdaftar"}
	}
	return err
}

func insertDomain(ctx context.Context, q *sqlc.Queries, in DomainInput) (sqlc.PermissionDomain, error) {
	description := strings.TrimSpace(in.Description)
	domain, err := q.CreateDomain(ctx, sqlc.CreateDomainParams{
		Code: in.Code, Name: strings.TrimSpace(in.Name), ModuleCode: in.Module,
		Description: utils.NullText(description),
	})
	if err != nil {
		return domain, err
	}
	after := map[string]any{"code": in.Code, "name": domain.Name, "module": in.Module}
	return domain, writeAudit(ctx, q, in.Actor, "PERMISSION_DOMAIN_CREATED", "permission_domains", nil, after)
}