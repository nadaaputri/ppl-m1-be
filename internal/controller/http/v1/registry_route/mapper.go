package registry_route

import (
	"ppl-m1-be/internal/usecase/registry_usecase"
	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

func toModule(r sqlc.ListModulesRow) moduleResponse {
	out := moduleResponse{Code: r.Code, Name: r.Name, DomainCount: r.DomainCount,
		PermissionCount: r.PermissionCount, CreatedAt: r.CreatedAt.In(utils.WIB),
		AppURL: utils.StringPtr(r.AppUrl)}
	if r.AdminUserID > 0 {
		out.AdminUserID, out.AdminName = &r.AdminUserID, &r.AdminName
	}
	return out
}

func toDomain(r sqlc.ListDomainsRow) domainResponse {
	return domainResponse{
		Code: r.Code, Name: r.Name, Description: utils.StringPtr(r.Description),
		Module: r.ModuleCode, Status: string(r.Status),
		PermissionCount: r.PermissionCount, CreatedAt: r.CreatedAt.In(utils.WIB),
	}
}

func toAction(a registry_usecase.Action) actionResponse {
	return actionResponse{Code: a.Code, Description: a.Description, IsStandard: a.IsStandard,
		Module: a.Module, Status: a.Status, PermissionCount: a.PermissionCount}
}

func toIndex(r sqlc.ListPermissionIndexRow) indexResponse {
	return indexResponse{Slug: r.Code, Domain: r.DomainCode, Module: r.ModuleCode, Status: string(r.Status)}
}

func mapList[T, R any](items []T, convert func(T) R) []R {
	out := make([]R, 0, len(items))
	for _, item := range items {
		out = append(out, convert(item))
	}
	return out
}