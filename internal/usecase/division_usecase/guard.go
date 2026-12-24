package division_usecase

import (
	"errors"
	"slices"
)

var (
	ErrGrantNotOwned = errors.New("hanya boleh memasang hak akses yang dimiliki sendiri")
	ErrOwnDivision   = errors.New("tidak boleh mengubah hak akses divisi sendiri")
)

type Actor struct {
	ID          int32
	IP          string
	Division    string
	Permissions []string
	IsSuper     bool
}

func (a Actor) canSet(divisionCode string, current, next []string) error {
	if a.IsSuper {
		return nil
	}
	if a.Division == divisionCode {
		return ErrOwnDivision
	}
	for _, code := range next {
		if !slices.Contains(current, code) && !slices.Contains(a.Permissions, code) {
			return ErrGrantNotOwned
		}
	}
	return nil
}