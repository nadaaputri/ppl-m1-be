package user_usecase

import (
	"testing"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

func TestAccountMappingKeepsSuperAdminFlag(t *testing.T) {
	cases := map[string]Account{
		"list":   toListedAccount(sqlc.ListAccountsRow{IsSuperAdmin: true}),
		"detail": toAccountDetail(sqlc.GetAccountByIDRow{IsSuperAdmin: true}),
		"update": toUpdatedAccount(sqlc.UpdateAccountRow{IsSuperAdmin: true}),
	}
	for name, account := range cases {
		if !account.IsSuperAdmin {
			t.Errorf("%s: is_super_admin hilang", name)
		}
	}
}