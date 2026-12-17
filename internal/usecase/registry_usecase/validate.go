package registry_usecase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

func validateEntries(ctx context.Context, q *sqlc.Queries, in RegisterInput) error {
	result := &EntryErrors{Fields: map[string]string{}}
	seen := map[string]bool{}
	for i, entry := range in.Entries {
		message, taken, err := checkEntry(ctx, q, in.Module, entry, seen)
		if err != nil {
			return err
		}
		seen[entry.Slug] = true
		if message != "" {
			result.Fields[fmt.Sprintf("permissions.%d.slug", i)] = message
			result.Conflict = result.Conflict || taken
		}
	}
	if len(result.Fields) > 0 {
		return result
	}
	return nil
}

func checkEntry(ctx context.Context, q *sqlc.Queries, module string, e Entry, seen map[string]bool) (string, bool, error) {
	if message := entryFormatError(e); message != "" {
		return message, false, nil
	}
	if seen[e.Slug] {
		return "Slug duplikat di dalam payload", false, nil
	}
	if message, err := domainRule(ctx, q, module, e.Domain); message != "" || err != nil {
		return message, false, err
	}
	if message, err := actionRule(ctx, q, actionOf(e.Slug)); message != "" || err != nil {
		return message, false, err
	}
	_, err := q.GetPermission(ctx, e.Slug)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return "Slug sudah terdaftar", err == nil, err
}