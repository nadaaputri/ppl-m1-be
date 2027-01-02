package audit_usecase

import (
	"database/sql"
	"time"

	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

type Filter struct {
	Search   string
	Action   string
	Resource string
	From     *time.Time
	Before   *time.Time
}

func listParams(in ListInput) sqlc.ListAuditLogsParams {
	f := in.Filter
	return sqlc.ListAuditLogsParams{
		IncludeAll: in.PartnerID == nil, PartnerID: utils.NullInt32(in.PartnerID),
		Search:   utils.NullText(utils.EscapeLike(f.Search)),
		Action:   utils.NullText(f.Action),
		Resource: utils.NullText(f.Resource),
		DateFrom: nullTime(f.From), CreatedBefore: nullTime(f.Before),
		PageLimit: int32(in.PerPage), PageOffset: int32((in.Page - 1) * in.PerPage),
	}
}

func countParams(p sqlc.ListAuditLogsParams) sqlc.CountAuditLogsParams {
	return sqlc.CountAuditLogsParams{
		IncludeAll: p.IncludeAll, PartnerID: p.PartnerID, Search: p.Search,
		Action: p.Action, Resource: p.Resource,
		DateFrom: p.DateFrom, CreatedBefore: p.CreatedBefore,
	}
}

func nullTime(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *t, Valid: true}
}