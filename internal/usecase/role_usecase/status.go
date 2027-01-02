package role_usecase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

var ErrRoleReserved = errors.New("peran bawaan tidak bisa dinonaktifkan")

type RoleInUseError struct{ Count int64 }

func (e *RoleInUseError) Error() string {
	return fmt.Sprintf("Peran masih dipakai %d akun aktif", e.Count)
}

type StatusInput struct {
	ID     int32
	Active bool
	Actor  Actor
}

func (u *Usecase) SetStatus(ctx context.Context, in StatusInput) (Role, error) {
	role, err := u.globalRole(ctx, in.ID)
	if err != nil {
		return Role{}, err
	}
	if !in.Active && slices.Contains(reservedCodes, role.Code) {
		return Role{}, ErrRoleReserved
	}
	if role.IsActive == in.Active {
		return toRole(role), nil
	}
	if !in.Active {
		if err := u.ensureUnused(ctx, in.ID); err != nil {
			return Role{}, err
		}
	}
	return u.saveStatus(ctx, in)
}

func (u *Usecase) ensureUnused(ctx context.Context, id int32) error {
	count, err := u.store.CountActiveRoleUsers(ctx, id)
	if err != nil {
		return err
	}
	if count > 0 {
		return &RoleInUseError{Count: count}
	}
	return nil
}

func (u *Usecase) saveStatus(ctx context.Context, in StatusInput) (Role, error) {
	row, err := u.store.SetRoleStatus(ctx, sqlc.SetRoleStatusParams{
		ID: in.ID, IsActive: in.Active,
		ActorID: in.Actor.ID, IpAddress: utils.NullText(in.Actor.IP),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return u.unchangedStatus(ctx, in)
	}
	if err != nil {
		return Role{}, err
	}
	return toRole(sqlc.Role(row)), nil
}

func (u *Usecase) unchangedStatus(ctx context.Context, in StatusInput) (Role, error) {
	if !in.Active {
		if err := u.ensureUnused(ctx, in.ID); err != nil {
			return Role{}, err
		}
	}
	role, err := u.globalRole(ctx, in.ID)
	return toRole(role), err
}