package registry_usecase

import (
	"context"
	"database/sql"
	"errors"

	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

func (u *Usecase) Register(ctx context.Context, in RegisterInput) ([]sqlc.Permission, error) {
	if len(in.Entries) == 0 || len(in.Entries) > maxEntries {
		return nil, &FieldError{"permissions", "Isi 1 sampai 100 hak akses"}
	}
	_, err := u.q.GetModule(ctx, in.Module)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, &FieldError{"module", "Modul belum terdaftar"}
	}
	if err != nil {
		return nil, err
	}
	var out []sqlc.Permission
	err = u.inTx(ctx, func(q *sqlc.Queries) (err error) {
		out, err = registerAll(ctx, q, in)
		return err
	})
	if utils.IsUniqueViolation(err) {
		err = &EntryErrors{Fields: map[string]string{"permissions.0.slug": "Slug sudah terdaftar"}, Conflict: true}
	}
	return out, err
}