package registry_usecase

import (
	"errors"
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

var ErrPermissionNotFound = errors.New("hak akses tidak ditemukan")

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
