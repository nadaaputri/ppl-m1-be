package registry_usecase

import (
	"context"
	"database/sql"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

// Reference mengumpulkan data acuan registry (modul, domain, aksi, index slug).
func (u *Usecase) Reference(ctx context.Context) (Reference, error) {
	modules, err := u.store.ListRegistryModules(ctx, sql.NullString{})
	if err != nil {
		return Reference{}, err
	}
	domains, err := u.store.ListRegistryDomains(ctx, sql.NullString{})
	if err != nil {
		return Reference{}, err
	}
	custom, err := u.store.ListCustomActions(ctx)
	if err != nil {
		return Reference{}, err
	}
	index, err := u.store.ListPermissionIndex(ctx)
	if err != nil {
		return Reference{}, err
	}
	return buildReference(modules, domains, custom, index), nil
}

func buildReference(
	modules []sqlc.ListRegistryModulesRow,
	domains []sqlc.ListRegistryDomainsRow,
	custom []sqlc.ListCustomActionsRow,
	index []sqlc.ListPermissionIndexRow,
) Reference {
	ref := Reference{
		Modules:     make([]Module, 0, len(modules)),
		Domains:     make([]Domain, 0, len(domains)),
		Permissions: make([]PermissionSummary, 0, len(index)),
	}
	for _, row := range modules {
		ref.Modules = append(ref.Modules, toModule(row))
	}
	for _, row := range domains {
		ref.Domains = append(ref.Domains, toDomain(row))
	}
	usage := map[string]int{}
	for _, row := range index {
		usage[row.ActionCode]++
		ref.Permissions = append(ref.Permissions, PermissionSummary{
			Slug: row.Code, Domain: row.DomainCode, Module: row.ModuleCode, Status: string(row.Status),
		})
	}
	ref.Actions = buildActions(custom, usage)
	return ref
}

// buildActions menggabungkan 25 aksi standar dengan aksi kustom.
func buildActions(custom []sqlc.ListCustomActionsRow, usage map[string]int) []Action {
	actions := make([]Action, 0, len(StandardActions)+len(custom))
	for _, a := range StandardActions {
		actions = append(actions, Action{
			Code: a.Code, Description: a.Description, IsStandard: true,
			Status: string(sqlc.ReviewStatusApproved), PermissionCount: usage[a.Code],
		})
	}
	for _, row := range custom {
		module := row.ModuleCode
		actions = append(actions, Action{
			Code: row.Code, Description: row.Description, Module: &module,
			Status: string(row.Status), PermissionCount: usage[row.Code],
		})
	}
	return actions
}
