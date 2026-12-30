package sso_usecase

import (
	"context"
	"database/sql"
	"errors"

	"ppl-m1-be/internal/usecase/auth_usecase"
	"ppl-m1-be/internal/usecase/repository/sqlc"
)

var ErrInvalidHandoffCode = errors.New("kode serah-terima tidak valid")

type ExchangeInput struct {
	Code   string
	Module string
	IP     string
}

func (u *Usecase) Exchange(ctx context.Context, in ExchangeInput) (auth_usecase.LoginResult, error) {
	email, err := u.store.ConsumeHandoffCode(ctx, sqlc.ConsumeHandoffCodeParams{
		CodeHash: hashCode(in.Code), ModuleCode: in.Module,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return auth_usecase.LoginResult{}, ErrInvalidHandoffCode
	}
	if err != nil {
		return auth_usecase.LoginResult{}, err
	}
	result, err := u.issuer.IssueForEmail(ctx, email, in.IP)
	if errors.Is(err, auth_usecase.ErrInvalidCredentials) {
		return auth_usecase.LoginResult{}, ErrInvalidHandoffCode
	}
	return result, err
}