package role_usecase

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

func (u *Usecase) ListPermissions(ctx context.Context, in PermissionListInput) (PermissionListResult, error) {
	total, err := u.store.CountPermissions(ctx)
	if err != nil {
		return PermissionListResult{}, err
	}
	rows, err := u.store.ListPermissions(ctx, sqlc.ListPermissionsParams{
		PageLimit: int32(in.PerPage), PageOffset: int32((in.Page - 1) * in.PerPage),
	})
	if err != nil {
		return PermissionListResult{}, err
	}
	return PermissionListResult{Items: toPermissions(rows), Total: int(total)}, nil
}

func toPermissions(rows []sqlc.ListPermissionsRow) []Permission {
	items := make([]Permission, 0, len(rows))
	for _, row := range rows {
		items = append(items, Permission{
			Code: row.Code, Module: row.Module,
			Name: row.Name, Description: row.Description,
		})
	}
	return items
}

func (u *Usecase) GetRolePermissions(ctx context.Context, roleID int32) ([]string, error) {
	if _, err := u.globalRole(ctx, roleID); err != nil {
		return nil, err
	}
	return u.store.GetRolePermissionCodes(ctx, roleID)
}

func (u *Usecase) globalRole(ctx context.Context, id int32) (sqlc.Role, error) {
	role, err := u.store.GetGlobalRoleByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return role, ErrRoleNotFound
	}
	return role, err
}

func (u *Usecase) SetRolePermissions(ctx context.Context, roleID int32, codes []string, actor Actor) error {
	role, err := u.globalRole(ctx, roleID)
	if err != nil {
		return err
	}
	if err := u.validatePermissionCodes(ctx, codes); err != nil {
		return err
	}
	current, err := u.store.GetRolePermissionCodes(ctx, roleID)
	if err != nil {
		return err
	}
	if err := actor.canSet(role.Code, current, codes); err != nil {
		return err
	}
	return u.store.SetRolePermissions(ctx, setParams(roleID, codes, actor))
}

func setParams(roleID int32, codes []string, actor Actor) sqlc.SetRolePermissionsParams {
	return sqlc.SetRolePermissionsParams{
		RoleID: roleID, PermissionCodes: strings.Join(codes, ","),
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
