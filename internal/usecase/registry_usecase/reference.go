package registry_usecase

import (
	"context"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

type Action struct {
	Code, Description, Status string
	Module                    *string
	IsStandard                bool
	PermissionCount           int32
}

type Reference struct {
	Modules     []sqlc.ListModulesRow
	Domains     []sqlc.ListDomainsRow
	Actions     []Action
	Permissions []sqlc.ListPermissionIndexRow
}

func (u *Usecase) Reference(ctx context.Context) (ref Reference, err error) {
	if ref.Modules, err = u.q.ListModules(ctx); err != nil {
		return ref, err
	}
	if ref.Domains, err = u.q.ListDomains(ctx); err != nil {
		return ref, err
	}
	if ref.Permissions, err = u.q.ListPermissionIndex(ctx); err != nil {
		return ref, err
	}
	ref.Actions, err = u.listActions(ctx)
	return ref, err
}