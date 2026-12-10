package division_usecase

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

func (u *Usecase) GetPermissions(ctx context.Context, divisionID int32) ([]string, error) {
	_, err := u.store.GetDivisionByID(ctx, divisionID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDivisionNotFound
	}
	if err != nil {
		return nil, err
	}
	return u.store.GetDivisionPermissionCodes(ctx, divisionID)
}

// SetPermissions mengganti seluruh izin divisi; daftar kosong menghapus semuanya.
func (u *Usecase) SetPermissions(ctx context.Context, in SetPermissionsInput) error {
	if _, err := u.GetPermissions(ctx, in.DivisionID); err != nil {
		return err
	}
	if err := utils.ValidateAssignablePermissions(ctx, u.store, in.Codes); err != nil {
		return err
	}
	return u.store.SetDivisionPermissions(ctx, sqlc.SetDivisionPermissionsParams{
		DivisionID:      in.DivisionID,
		PermissionCodes: strings.Join(in.Codes, ","),
		ActorID:         in.ActorID,
		IpAddress:       utils.NullText(in.IP),
	})
}
