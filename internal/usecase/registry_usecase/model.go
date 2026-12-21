package registry_usecase

import (
	"errors"
	"time"
)

// PermissionEntry adalah satu entri hak akses pada payload registrasi
// (kontrak hak akses Bagian 5.1).
type PermissionEntry struct {
	Slug              string
	Name              string
	Description       string
	Domain            string
	ActionDescription string
}

// Slug adalah hasil pemecahan slug domain.entitas.aksi.
type Slug struct {
	Domain string
	Entity string
	Action string
}

// StandardAction adalah aksi dari kosakata standar kontrak (Bagian 2.5.1).
type StandardAction struct {
	Code        string
	Description string
}

// Actor adalah akun yang sedang mengelola registry.
type Actor struct {
	UserID       int32
	IsSuperAdmin bool
	Module       *string // kode modul bila akun admin modul
	IP           string
}

type Module struct {
	Code            string
	Name            string
	AdminUserID     *int32
	AdminName       *string
	AppURL          *string
	DomainCount     int32
	PermissionCount int32
	CreatedAt       time.Time
}

type Domain struct {
	Code            string
	Name            string
	Description     *string
	Module          string
	Status          string
	PermissionCount int32
	CreatedAt       time.Time
}

type Action struct {
	Code            string
	Description     string
	IsStandard      bool
	Module          *string // nil untuk aksi standar
	Status          string
	PermissionCount int
}

type PermissionSummary struct {
	Slug   string
	Domain string
	Module string
	Status string
}

type Reference struct {
	Modules     []Module
	Domains     []Domain
	Actions     []Action
	Permissions []PermissionSummary
}

type ModuleInput struct {
	Code        string
	Name        string
	AdminUserID *int32
	AppURL      *string // nil atau kosong berarti modul belum punya aplikasi
}

type DomainInput struct {
	Module      string
	Code        string
	Name        string
	Description string
}

var (
	ErrModuleNotFound = errors.New("modul tidak ditemukan")
	ErrDomainNotFound = errors.New("domain tidak ditemukan")
)

// FieldError adalah galat validasi pada satu field form.
type FieldError struct {
	Field   string
	Message string
}

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }

// OwnershipError dikembalikan bila admin modul menyentuh data modul lain.
type OwnershipError struct {
	OwnModule string
}

func (e *OwnershipError) Error() string {
	return "Anda hanya boleh mengelola data modul " + e.OwnModule
}
