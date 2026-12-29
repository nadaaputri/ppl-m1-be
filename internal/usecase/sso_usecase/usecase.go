package sso_usecase

import (
	"context"
	"time"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

type moduleStore interface {
	ListAccessibleModules(ctx context.Context, userID int32) ([]sqlc.ListAccessibleModulesRow, error)
	CreateHandoffCode(ctx context.Context, arg sqlc.CreateHandoffCodeParams) error
}

type Usecase struct {
	store moduleStore
	now   func() time.Time
}

func New(store moduleStore) *Usecase {
	return &Usecase{store: store, now: time.Now}
}

func (u *Usecase) ListModules(ctx context.Context, userID int32) ([]sqlc.ListAccessibleModulesRow, error) {
	return u.store.ListAccessibleModules(ctx, userID)
}