package registry_usecase

import (
	"context"

	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

type ListInput struct {
	Search, Domain, Module, Status string
	Page, PerPage                  int
}

func (u *Usecase) List(ctx context.Context, in ListInput) ([]sqlc.ListRegistryPermissionsRow, int, error) {
	filter := toFilter(in)
	total, err := u.q.CountRegistryPermissions(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	rows, err := u.q.ListRegistryPermissions(ctx, sqlc.ListRegistryPermissionsParams{
		Search: filter.Search, DomainCode: filter.DomainCode,
		ModuleCode: filter.ModuleCode, Status: filter.Status,
		PageLimit: int32(in.PerPage), PageOffset: int32((in.Page - 1) * in.PerPage),
	})
	return rows, int(total), err
}

func toFilter(in ListInput) sqlc.CountRegistryPermissionsParams {
	search := in.Search
	if search != "" {
		search = "%" + utils.EscapeLike(search) + "%"
	}
	return sqlc.CountRegistryPermissionsParams{
		Search: utils.NullText(search), DomainCode: utils.NullText(in.Domain),
		ModuleCode: utils.NullText(in.Module), Status: utils.NullText(in.Status),
	}
}