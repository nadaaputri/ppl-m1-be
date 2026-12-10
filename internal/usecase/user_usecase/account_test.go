package user_usecase

import (
	"context"
	"testing"
)

func TestToAccountParamsAllowsGlobalAccount(t *testing.T) {
	params := toAccountParams(AccountInput{
		Name:      "Pengguna Global",
		Email:     "global@example.com",
		Role:      "administrator",
		Division:  "pusat",
		CreatedBy: 1,
	}, "hashed-password", 2, 3)

	if params.PartnerID.Valid {
		t.Fatal("partner_id harus NULL untuk akun global")
	}
}

func TestToAccountParamsKeepsPartnerID(t *testing.T) {
	partnerID := int32(9)
	params := toAccountParams(AccountInput{
		PartnerID: &partnerID,
		CreatedBy: 1,
	}, "hashed-password", 2, 3)

	if !params.PartnerID.Valid || params.PartnerID.Int32 != partnerID {
		t.Fatalf("partner_id tidak tersimpan: %+v", params.PartnerID)
	}
}

func TestUpdateParamsDivision(t *testing.T) {
	empty := ""
	name := "Nama Baru"
	cases := []struct {
		label     string
		in        UpdateAccountInput
		wantClear bool
	}{
		{"tidak dikirim berarti tidak berubah", UpdateAccountInput{Name: &name}, false},
		{"string kosong berarti dikosongkan", UpdateAccountInput{Division: &empty}, true},
	}

	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			params, err := (&Usecase{}).updateParams(context.Background(), tc.in)
			if err != nil {
				t.Fatalf("error tidak terduga: %v", err)
			}
			if params.ClearDivision != tc.wantClear {
				t.Fatalf("ClearDivision = %v, ingin %v", params.ClearDivision, tc.wantClear)
			}
			if params.DivisionID.Valid {
				t.Fatalf("division_id harus kosong: %+v", params.DivisionID)
			}
		})
	}
}
