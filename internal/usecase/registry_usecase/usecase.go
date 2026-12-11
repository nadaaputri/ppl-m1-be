package registry_usecase

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"unicode/utf8"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

type registryStore interface {
	ListRegistryModules(context.Context, sql.NullString) ([]sqlc.ListRegistryModulesRow, error)
	ListRegistryDomains(context.Context, sql.NullString) ([]sqlc.ListRegistryDomainsRow, error)
	ListCustomActions(context.Context) ([]sqlc.ListCustomActionsRow, error)
	ListPermissionIndex(context.Context) ([]sqlc.ListPermissionIndexRow, error)
	GetModuleAdminCandidate(context.Context, int32) (sqlc.GetModuleAdminCandidateRow, error)
	CreateRegistryModule(context.Context, sqlc.CreateRegistryModuleParams) (string, error)
	UpdateRegistryModule(context.Context, sqlc.UpdateRegistryModuleParams) (string, error)
	CreateRegistryDomain(context.Context, sqlc.CreateRegistryDomainParams) (string, error)
	SetRegistryDomainStatus(context.Context, sqlc.SetRegistryDomainStatusParams) (string, error)

	CountRegistryPermissions(context.Context, sqlc.CountRegistryPermissionsParams) (int64, error)
	ListRegistryPermissions(context.Context, sqlc.ListRegistryPermissionsParams) ([]sqlc.ListRegistryPermissionsRow, error)
	ListRegistryPermissionsByCodes(context.Context, string) ([]sqlc.ListRegistryPermissionsByCodesRow, error)
	RegisterRegistryPermissions(context.Context, sqlc.RegisterRegistryPermissionsParams) error
	UpdateRegistryPermission(context.Context, sqlc.UpdateRegistryPermissionParams) (string, error)
	DeleteRegistryPermission(context.Context, sqlc.DeleteRegistryPermissionParams) (string, error)

	CreateRegistryAction(context.Context, sqlc.CreateRegistryActionParams) (string, error)
	ReviewRegistryAction(context.Context, sqlc.ReviewRegistryActionParams) (string, error)
	ReviewRegistryPermission(context.Context, sqlc.ReviewRegistryPermissionParams) (string, error)
}

type Usecase struct {
	store registryStore
}

func New(store registryStore) *Usecase {
	return &Usecase{store: store}
}

// requiredText memangkas spasi lalu memeriksa isian wajib dan panjang maksimal.
func requiredText(field, label, value string, max int) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", &FieldError{field, label + " wajib diisi"}
	}
	if utf8.RuneCountInString(value) > max {
		return "", &FieldError{field, fmt.Sprintf("%s maksimal %d karakter", label, max)}
	}
	return value, nil
}
