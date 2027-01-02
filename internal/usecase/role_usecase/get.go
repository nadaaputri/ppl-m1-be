package role_usecase

import "context"

func (u *Usecase) Get(ctx context.Context, id int32) (Role, error) {
	role, err := u.globalRole(ctx, id)
	if err != nil {
		return Role{}, err
	}
	return toRole(role), nil
}