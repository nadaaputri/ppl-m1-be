package registry_usecase

import (
	"context"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

func (u *Usecase) listActions(ctx context.Context) ([]Action, error) {
	counts, err := u.q.CountPermissionsByAction(ctx)
	if err != nil {
		return nil, err
	}
	custom, err := u.q.ListCustomActions(ctx)
	if err != nil {
		return nil, err
	}
	return append(toStandardActions(counts), toCustomActions(custom)...), nil
}

func toStandardActions(counts []sqlc.CountPermissionsByActionRow) []Action {
	total := make(map[string]int32, len(counts))
	for _, row := range counts {
		total[row.ActionCode] = row.Total
	}
	out := make([]Action, 0, len(standardActions))
	for _, a := range standardActions {
		out = append(out, Action{Code: a[0], Description: a[1], Status: "approved",
			IsStandard: true, PermissionCount: total[a[0]]})
	}
	return out
}

func toCustomActions(rows []sqlc.ListCustomActionsRow) []Action {
	out := make([]Action, 0, len(rows))
	for _, row := range rows {
		module := row.ModuleCode
		out = append(out, Action{Code: row.Code, Description: row.Description,
			Status: string(row.Status), Module: &module, PermissionCount: row.PermissionCount})
	}
	return out
}