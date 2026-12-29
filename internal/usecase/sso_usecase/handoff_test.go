package sso_usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

func m3Rows() []sqlc.ListAccessibleModulesRow {
	return []sqlc.ListAccessibleModulesRow{{Code: "m3", Name: "Partner", AppUrl: "https://m3.araya.id"}}
}

func clocked(stub *storeStub) (*Usecase, time.Time) {
	at := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	uc := New(stub)
	uc.now = func() time.Time { return at }
	return uc, at
}

func assertStored(t *testing.T, stub *storeStub, code string, at time.Time) {
	t.Helper()
	if len(stub.created) != 1 {
		t.Fatalf("harus menyimpan 1 kode, tersimpan %d", len(stub.created))
	}
	p := stub.created[0]
	if p.CodeHash != hashCode(code) || p.CodeHash == code {
		t.Fatal("yang disimpan harus hash SHA-256, bukan kode asli")
	}
	if p.UserID != 7 || p.ModuleCode != "m3" || p.IpAddress.String != "10.0.0.1" {
		t.Fatalf("parameter simpan tidak sesuai: %+v", p)
	}
	if !p.ExpiresAt.Equal(at.Add(60 * time.Second)) {
		t.Fatalf("kedaluwarsa harus 60 detik, didapat %v", p.ExpiresAt)
	}
}

func TestHandoffStoresHashAndReturnsRedirect(t *testing.T) {
	stub := &storeStub{rows: m3Rows()}
	uc, at := clocked(stub)
	res, err := uc.Handoff(context.Background(), HandoffInput{UserID: 7, Module: "m3", IP: "10.0.0.1"})
	if err != nil || len(res.Code) != 43 || res.ExpiresIn != 60 {
		t.Fatalf("hasil tidak sesuai: %+v %v", res, err)
	}
	if want := "https://m3.araya.id/sso/callback?code=" + res.Code; res.RedirectURL != want {
		t.Fatalf("redirect_url %q, mau %q", res.RedirectURL, want)
	}
	assertStored(t, stub, res.Code, at)
}

func TestHandoffRejectsModuleNotInAllowedList(t *testing.T) {
	stub := &storeStub{rows: m3Rows()}
	_, err := New(stub).Handoff(context.Background(), HandoffInput{UserID: 7, Module: "m4"})
	if !errors.Is(err, ErrModuleNotAllowed) || len(stub.created) != 0 {
		t.Fatalf("harus ditolak tanpa menyimpan kode: %v, tersimpan %d", err, len(stub.created))
	}
}

func TestHandoffCodesAreUnique(t *testing.T) {
	uc := New(&storeStub{rows: m3Rows()})
	a, _ := uc.Handoff(context.Background(), HandoffInput{UserID: 7, Module: "m3"})
	b, _ := uc.Handoff(context.Background(), HandoffInput{UserID: 7, Module: "m3"})
	if a.Code == "" || a.Code == b.Code {
		t.Fatal("kode harus acak dan berbeda setiap panggilan")
	}
}

func TestHandoffReturnsStoreError(t *testing.T) {
	boom := errors.New("db mati")
	uc := New(&storeStub{rows: m3Rows(), createErr: boom})
	if _, err := uc.Handoff(context.Background(), HandoffInput{UserID: 7, Module: "m3"}); !errors.Is(err, boom) {
		t.Fatalf("error store harus diteruskan, didapat %v", err)
	}
}

func TestHashCodeKnownVector(t *testing.T) {
	want := "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if got := hashCode("abc"); got != want {
		t.Fatalf("SHA-256 hex salah: %s", got)
	}
}