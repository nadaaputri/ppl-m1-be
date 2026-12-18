package registry_usecase

import (
	"context"
	"database/sql"
	"errors"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

func domainRule(ctx context.Context, q *sqlc.Queries, module, code string) (string, error) {
	domain, err := q.GetDomain(ctx, code)
	if errors.Is(err, sql.ErrNoRows) {
		return "Domain belum terdaftar", nil
	}
	if err != nil {
		return "", err
	}
	if domain.ModuleCode != module {
		return "Domain milik modul " + domain.ModuleCode, nil
	}
	if domain.Status != sqlc.DomainStatusActive {
		return "Domain sedang ditangguhkan", nil
	}
	return "", nil
}

func actionRule(ctx context.Context, q *sqlc.Queries, code string) (string, error) {
	if standard, ok := actionSynonyms[code]; ok {
		return "Aksi ini sinonim, gunakan " + standard, nil
	}
	action, err := q.GetAction(ctx, code)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err == nil && action.Status == sqlc.ReviewStatusRejected {
		return "Aksi ini sudah ditolak super admin", nil
	}
	return "", err
}