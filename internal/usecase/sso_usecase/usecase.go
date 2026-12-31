package sso_usecase

import (
	"context"
	"time"

	"ppl-m1-be/internal/usecase/auth_usecase"
	"ppl-m1-be/internal/usecase/repository/sqlc"
)

type moduleStore interface {
	ListAccessibleModules(ctx context.Context, userID int32) ([]sqlc.ListAccessibleModulesRow, error)
	CreateHandoffCode(ctx context.Context, arg sqlc.CreateHandoffCodeParams) error
	ConsumeHandoffCode(ctx context.Context, arg sqlc.ConsumeHandoffCodeParams) (string, error)
}

type TokenIssuer interface {
	IssueForEmail(ctx context.Context, email, ip string) (auth_usecase.LoginResult, error)
}

type Usecase struct {
	store  moduleStore
	issuer TokenIssuer
	now    func() time.Time
}

func New(store moduleStore) *Usecase {
	return &Usecase{store: store, now: time.Now}
}

func (u *Usecase) WithIssuer(issuer TokenIssuer) *Usecase {
	u.issuer = issuer
	return u
}

func (u *Usecase) ListModules(ctx context.Context, userID int32) ([]sqlc.ListAccessibleModulesRow, error) {
	return u.store.ListAccessibleModules(ctx, userID)
}