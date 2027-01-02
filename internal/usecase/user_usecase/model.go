package user_usecase

import (
	"context"
	"errors"
	"time"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

const partnerRoleCode = "partner"

var (
	ErrEmailTaken   = errors.New("email sudah terdaftar")
)

type userStore interface {
	GetGlobalRoleIDByCode(ctx context.Context, code string) (int32, error)
	GetGlobalDivisionIDByCode(ctx context.Context, code string) (int32, error)
	CreateAccount(ctx context.Context, arg sqlc.CreateAccountParams) (sqlc.CreateAccountRow, error)
	CountAccounts(ctx context.Context, arg sqlc.CountAccountsParams) (int64, error)
	ListAccounts(ctx context.Context, arg sqlc.ListAccountsParams) ([]sqlc.ListAccountsRow, error)
	GetAccountForStatus(ctx context.Context, arg sqlc.GetAccountForStatusParams) (sqlc.GetAccountForStatusRow, error)
	SetAccountStatus(ctx context.Context, arg sqlc.SetAccountStatusParams) (sqlc.SetAccountStatusRow, error)
	GetAccountByID(ctx context.Context, id int32) (sqlc.GetAccountByIDRow, error)
	UpdateAccount(ctx context.Context, arg sqlc.UpdateAccountParams) (sqlc.UpdateAccountRow, error)
}

type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string {
	return "data tidak valid"
}

type AccountInput struct {
	PartnerID   *int32
	CreatedBy   int32
	Name        string
	Email       string
	Password    string
	Role        string
	Division    string
	UnitUsahaID *int32
	IP          string
	ActorLabel  string
}

type Account struct {
	ID          int32
	Name        string
	Email       string
	Role        *string
	Division    *string
	PartnerID   *int32
	UnitUsahaID *int32
	IsActive    bool
	CreatedAt   time.Time
	IsSuperAdmin bool
}

type AccountListInput struct {
	PartnerID   *int32
	Search      string
	Role        string
	Division    string
	UnitUsahaID *int32
	IsActive    *bool
	Sort        string
	Page        int
	PerPage     int
}

type AccountListResult struct {
	Items []Account
	Total int
}

type UpdateAccountInput struct {
	ActorID       int32
	ActorIsSuper  bool
	TargetID      int32
	Name          *string
	Role          *string
	Division      *string
	ClearDivision bool
	IP            string
}