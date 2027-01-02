package role_usecase

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

type UpdateInput struct {
	ID             int32
	Name           *string
	SetDescription bool
	Description    string
	Actor          Actor
}

func (u *Usecase) Update(ctx context.Context, in UpdateInput) (Role, error) {
	role, err := u.globalRole(ctx, in.ID)
	if err != nil {
		return Role{}, err
	}
	if in.Name == nil && !in.SetDescription {
		return toRole(role), nil
	}
	row, err := u.store.UpdateRole(ctx, toUpdateParams(in))
	if errors.Is(err, sql.ErrNoRows) {
		return Role{}, ErrRoleNotFound
	}
	if err != nil {
		return Role{}, err
	}
	return toRole(sqlc.Role(row)), nil
}

func toUpdateParams(in UpdateInput) sqlc.UpdateRoleParams {
	var name sql.NullString
	if in.Name != nil {
		name = utils.NullText(strings.TrimSpace(*in.Name))
	}
	return sqlc.UpdateRoleParams{
		ID: in.ID, Name: name, SetDescription: in.SetDescription,
		Description: utils.NullText(strings.TrimSpace(in.Description)),
		ActorID:     in.Actor.ID, IpAddress: utils.NullText(in.Actor.IP),
	}
}