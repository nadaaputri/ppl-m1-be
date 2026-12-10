package utils

import (
	"context"
	"errors"
	"strings"
)

// Aturan memasang izin ke peran atau divisi.

var (
	ErrPermissionNotFound    = errors.New("permission tidak terdaftar")
	ErrDuplicatePermission   = errors.New("permission duplikat")
	ErrInvalidPermissionCode = errors.New("kode permission tidak valid")
	ErrAccountPermission     = errors.New("permission melekat pada akun")
	ErrPermissionNotApproved = errors.New("permission belum disetujui")
)

// Izin iam.permission.* melekat pada super admin dan admin modul.
const accountPermissionPrefix = "iam.permission."

type PermissionCounter interface {
	CountPermissionsByCodes(context.Context, string) (int64, error)
	CountRegisteredPermissionsByCodes(context.Context, string) (int64, error)
}

// ValidateAssignablePermissions memastikan semua kode ada dan sudah disetujui.
func ValidateAssignablePermissions(ctx context.Context, store PermissionCounter, codes []string) error {
	if err := checkPermissionCodes(codes); err != nil {
		return err
	}
	count, err := store.CountPermissionsByCodes(ctx, strings.Join(codes, ","))
	if err != nil {
		return err
	}
	if int(count) != len(codes) {
		return unassignableReason(ctx, store, codes)
	}
	return nil
}

// PermissionAssignmentMessage mengembalikan pesan untuk pengguna. ok bernilai
// false kalau error tersebut bukan kesalahan input.
func PermissionAssignmentMessage(err error) (message string, ok bool) {
	switch {
	case errors.Is(err, ErrPermissionNotFound):
		return "Permission tidak terdaftar", true
	case errors.Is(err, ErrDuplicatePermission):
		return "Terdapat kode permission duplikat", true
	case errors.Is(err, ErrInvalidPermissionCode):
		return "Format kode permission tidak valid", true
	case errors.Is(err, ErrPermissionNotApproved):
		return "Permission belum disetujui", true
	case errors.Is(err, ErrAccountPermission):
		return "Izin iam.permission.* hanya untuk super admin dan admin modul, tidak bisa dipasang ke peran atau divisi", true
	}
	return "", false
}

// Membedakan kode yang tidak ada dari kode yang ada tetapi belum/tidak disetujui.
func unassignableReason(ctx context.Context, store PermissionCounter, codes []string) error {
	count, err := store.CountRegisteredPermissionsByCodes(ctx, strings.Join(codes, ","))
	if err != nil {
		return err
	}
	if int(count) == len(codes) {
		return ErrPermissionNotApproved
	}
	return ErrPermissionNotFound
}

func checkPermissionCodes(codes []string) error {
	seen := make(map[string]bool, len(codes))
	for _, code := range codes {
		if code == "" || strings.TrimSpace(code) != code || strings.Contains(code, ",") {
			return ErrInvalidPermissionCode
		}
		if strings.HasPrefix(code, accountPermissionPrefix) {
			return ErrAccountPermission
		}
		if seen[code] {
			return ErrDuplicatePermission
		}
		seen[code] = true
	}
	return nil
}
