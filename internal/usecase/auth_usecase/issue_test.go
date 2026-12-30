package auth_usecase

import (
	"context"
	"errors"
	"testing"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

func TestIssueForEmailSuccess(t *testing.T) {
	uc, store := newLoginTestUsecase(t, loginTestRow())
	result, err := uc.IssueForEmail(context.Background(), " USER@EXAMPLE.COM ", "10.0.0.1")
	if err != nil || store.email != "user@example.com" || result.ExpiresIn != 28800 {
		t.Fatalf("hasil tidak sesuai: %+v %v", result, err)
	}
	claims := parseLoginClaims(t, uc, result)
	if claims.UserID != 7 || claims.Role != "staff" {
		t.Fatalf("klaim tidak sesuai: %+v", claims)
	}
}

func TestIssueForEmailRejectsUnknownAccount(t *testing.T) {
	uc, _ := newLoginTestUsecase(t, sqlc.GetUserByEmailRow{})
	_, err := uc.IssueForEmail(context.Background(), "tidak@ada.id", "")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("akun tidak ada harus ditolak, didapat %v", err)
	}
}

func TestIssueForEmailRejectsInactiveAccount(t *testing.T) {
	cases := map[string]func(*sqlc.GetUserByEmailRow){
		"akun":   func(r *sqlc.GetUserByEmailRow) { r.IsActive = false },
		"peran":  func(r *sqlc.GetUserByEmailRow) { r.RoleActive = false },
		"divisi": func(r *sqlc.GetUserByEmailRow) { r.DivisionActive = false },
	}
	for name, mutate := range cases {
		row := loginTestRow()
		mutate(&row)
		uc, _ := newLoginTestUsecase(t, row)
		if _, err := uc.IssueForEmail(context.Background(), row.Email, ""); !errors.Is(err, ErrInvalidCredentials) {
			t.Errorf("%s nonaktif harus ditolak, didapat %v", name, err)
		}
	}
}