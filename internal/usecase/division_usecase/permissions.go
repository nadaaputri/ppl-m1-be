package division_usecase

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

func (u *Usecase) GetPermissions(ctx context.Context, id int32) ([]string, error) {
	if _, err := u.byID(ctx, id); err != nil {
		return nil, err
	}
	return u.store.GetDivisionPermissionCodes(ctx, id)
}

func (u *Usecase) byID(ctx context.Context, id int32) (sqlc.Division, error) {
	row, err := u.store.GetDivisionByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return row, ErrDivisionNotFound
	}
	return row, err
}

func (u *Usecase) SetPermissions(ctx context.Context, id int32, codes []string, actor Actor) error {
	division, err := u.byID(ctx, id)
	if err != nil {
		return err
	}
	if err := u.validatePermissionCodes(ctx, codes); err != nil {
		return err
	}
	current, err := u.store.GetDivisionPermissionCodes(ctx, id)
	if err != nil {
		return err
	}
	if err := actor.canSet(division.Code, current, codes); err != nil {
		return err
	}
	return u.store.SetDivisionPermissions(ctx, setParams(id, codes, actor))
}

func setParams(id int32, codes []string, actor Actor) sqlc.SetDivisionPermissionsParams {
	return sqlc.SetDivisionPermissionsParams{
		DivisionID: id, PermissionCodes: strings.Join(codes, ","),
		ActorID: actor.ID, IpAddress: utils.NullText(actor.IP),
	}
}

func (u *Usecase) validatePermissionCodes(ctx context.Context, codes []string) error {
	if err := checkPermissionCodes(codes); err != nil {
		return err
	}
	count, err := u.store.CountPermissionsByCodes(ctx, strings.Join(codes, ","))
	if err != nil {
		return err
	}
	if int(count) != len(codes) {
		return ErrPermissionNotFound
	}
	return nil
}

func checkPermissionCodes(codes []string) error {
	seen := make(map[string]bool, len(codes))
	for _, code := range codes {
		if code == "" || strings.TrimSpace(code) != code || strings.Contains(code, ",") {
			return ErrInvalidPermissionCode
		}
		if seen[code] {
			return ErrDuplicatePermission
		}
		seen[code] = true
	}
	return nil
}