package registry_usecase

import (
	"errors"
	"fmt"
	"time"
)

type Permission struct {
	Slug        string
	Name        string
	Description string
	Domain      string
	Module      string
	Status      string
	RoleCount   int32
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type PermissionFilter struct {
	Query   string
	Domain  string
	Module  string
	Status  string
	Page    int
	PerPage int
}

type PermissionList struct {
	Items []Permission
	Total int
}

// RegisterInput adalah payload registrasi (kontrak hak akses Bagian 5.1).
type RegisterInput struct {
	Version     string
	Module      string
	Permissions []PermissionEntry
}

var (
	ErrPermissionNotFound = errors.New("hak akses tidak ditemukan")
	ErrPermissionReviewed = errors.New("hak akses sudah ditinjau")
)

// ActionNotApprovedError: hak akses tidak bisa disetujui sebelum aksi kustomnya disetujui.
type ActionNotApprovedError struct {
	Action string
}

func (e *ActionNotApprovedError) Error() string {
	return fmt.Sprintf("Aksi kustom %q belum disetujui; setujui aksinya dulu di tab Aksi", e.Action)
}

// PayloadError memuat galat registrasi per field. Conflict bila ada slug yang sudah terdaftar.
type PayloadError struct {
	Fields   map[string]string
	Conflict bool
}

func (e *PayloadError) Error() string { return "payload tidak sesuai kontrak hak akses" }

// InUseError menolak penghapusan hak akses yang masih dibutuhkan.
type InUseError struct {
	Message string
}

func (e *InUseError) Error() string { return e.Message }
