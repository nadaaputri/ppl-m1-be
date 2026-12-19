package registry_usecase

import (
	"strings"
	"testing"
)

func TestProposalError(t *testing.T) {
	cases := []struct {
		name, code, desc string
		valid            bool
	}{
		{"valid", "dispatch", "Memberangkatkan barang", true},
		{"format salah", "Dispatch", "x", false},
		{"sinonim", "remove", "x", false},
		{"aksi standar", "view", "x", false},
		{"deskripsi kosong", "dispatch", "   ", false},
		{"deskripsi terlalu panjang", "dispatch", strings.Repeat("a", 256), false},
	}
	for _, tc := range cases {
		if got := proposalError(tc.code, tc.desc) == nil; got != tc.valid {
			t.Errorf("%s: valid=%v, diharapkan %v", tc.name, got, tc.valid)
		}
	}
}

func TestTextError(t *testing.T) {
	if textError("Verify Vendor", "Verifikasi data vendor") != nil {
		t.Error("input valid ditolak")
	}
	if textError("", "x") == nil || textError("x", "") == nil {
		t.Error("nama atau deskripsi kosong harus ditolak")
	}
}