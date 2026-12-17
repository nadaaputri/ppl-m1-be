package registry_usecase

import (
	"context"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

func replaceAdmin(ctx context.Context, q *sqlc.Queries, code string, userID *int32) error {
	if err := q.ClearModuleAdmins(ctx, code); err != nil {
		return err
	}
	return assignAdmin(ctx, q, code, userID)
}

func assignAdmin(ctx context.Context, q *sqlc.Queries, code string, userID *int32) error {
	if userID == nil {
		return nil
	}
	rows, err := q.AssignModuleAdmin(ctx, sqlc.AssignModuleAdminParams{Code: code, UserID: *userID})
	if err != nil {
		return err
	}
	if rows == 0 {
		return &FieldError{"admin_user_id", "Akun tidak ada, nonaktif, super admin, atau sudah admin modul lain"}
	}
	return nil
}

func (u *Usecase) findModule(ctx context.Context, code string) (sqlc.ListModulesRow, error) {
	rows, err := u.q.ListModules(ctx)
	if err != nil {
		return sqlc.ListModulesRow{}, err
	}
	for _, row := range rows {
		if row.Code == code {
			return row, nil
		}
	}
	return sqlc.ListModulesRow{}, ErrModuleNotFound
}