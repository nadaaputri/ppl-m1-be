package division_usecase

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

var (
	ErrCodeTaken             = errors.New("kode divisi global sudah dipakai")
	ErrDivisionNotFound      = errors.New("divisi tidak ditemukan")
	ErrPermissionNotFound    = errors.New("permission tidak terdaftar")
	ErrDuplicatePermission   = errors.New("permission duplikat")
	ErrInvalidPermissionCode = errors.New("kode permission tidak valid")
)

type divisionStore interface {
	CountDivisions(context.Context, sql.NullBool) (int64, error)
	ListDivisions(ctx context.Context, arg sqlc.ListDivisionsParams) ([]sqlc.Division, error)
	CreateDivision(ctx context.Context, arg sqlc.CreateDivisionParams) (sqlc.CreateDivisionRow, error)
	CountPermissionsByCodes(context.Context, string) (int64, error)
	GetDivisionByID(context.Context, int32) (sqlc.Division, error)
	GetDivisionPermissionCodes(context.Context, int32) ([]string, error)
	SetDivisionPermissions(context.Context, sqlc.SetDivisionPermissionsParams) error
}

type Division struct {
	ID        int32
	Code      string
	Name      string
	IsActive  bool
	CreatedAt time.Time
}

type ListInput struct {
	IsActive *bool
	Page     int
	PerPage  int
}

type ListResult struct {
	Items []Division
	Total int
}

type CreateInput struct {
	Code    string
	Name    string
	ActorID int32
	IP      string
}
