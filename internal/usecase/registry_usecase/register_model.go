package registry_usecase

import "errors"

var (
	ErrPermissionNotFound = errors.New("hak akses tidak ditemukan")
	ErrActionNotFound     = errors.New("aksi kustom tidak ditemukan")
	ErrAlreadyReviewed    = errors.New("sudah ditinjau")
	ErrActionNotApproved  = errors.New("aksi kustom belum disetujui")
)

const maxEntries = 100

type Entry struct {
	Slug, Name, Description, Domain, ActionDescription string
}

type RegisterInput struct {
	Module  string
	Entries []Entry
	Actor   Actor
	IsSuper bool
}

type EntryErrors struct {
	Fields   map[string]string
	Conflict bool
}

func (e *EntryErrors) Error() string { return "payload hak akses tidak valid" }