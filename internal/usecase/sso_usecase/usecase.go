package sso_usecase

import (
	"context"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

type moduleStore interface {
	ListAccessibleModules(ctx context.Context, userID int32) ([]sqlc.ListAccessibleModulesRow, error)
}

type Usecase struct {
	store moduleStore
}

func New(store moduleStore) *Usecase {
	return &Usecase{store: store}
}

func (u *Usecase) ListModules(ctx context.Context, userID int32) ([]sqlc.ListAccessibleModulesRow, error) {
	return u.store.ListAccessibleModules(ctx, userID)
}