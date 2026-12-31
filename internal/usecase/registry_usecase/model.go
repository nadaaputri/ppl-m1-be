package registry_usecase

import (
	"database/sql"
	"errors"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

var ErrModuleNotFound = errors.New("modul tidak ditemukan")

type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Message }

type Usecase struct {
	db *sql.DB
	q  *sqlc.Queries
}

func New(db *sql.DB, q *sqlc.Queries) *Usecase {
	return &Usecase{db: db, q: q}
}

type Actor struct {
	ID int32
	IP string
}

type ModuleInput struct {
	Code, Name  string
	AdminUserID *int32
	AppURL      *string
	Actor       Actor
}

type DomainInput struct {
	Module, Code, Name, Description string
	Actor                           Actor
}