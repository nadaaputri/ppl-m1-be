package role_usecase

import (
	"errors"
	"slices"
)

var (
	ErrGrantNotOwned = errors.New("hanya boleh memasang hak akses yang dimiliki sendiri")
	ErrOwnRole       = errors.New("tidak boleh mengubah hak akses peran sendiri")
)

type Actor struct {
	ID          int32
	IP          string
	Role        string
	Permissions []string
	IsSuper     bool
}

func (a Actor) canGrant(codes []string) error {
	if a.IsSuper {
		return nil
	}
	for _, code := range codes {
		if !slices.Contains(a.Permissions, code) {
			return ErrGrantNotOwned
		}
	}
	return nil
}

func (a Actor) canSet(roleCode string, current, next []string) error {
	if !a.IsSuper && a.Role == roleCode {
		return ErrOwnRole
	}
	added := slices.DeleteFunc(slices.Clone(next), func(c string) bool {
		return slices.Contains(current, c)
	})
	return a.canGrant(added)
}