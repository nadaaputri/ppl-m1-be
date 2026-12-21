package sso_usecase

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"ppl-m1-be/internal/usecase/audit_usecase"
	"ppl-m1-be/internal/usecase/auth_usecase"
	"ppl-m1-be/internal/usecase/repository/sqlc"
)

type storeStub struct {
	modules  []sqlc.ListAccessibleModulesRow
	created  []sqlc.CreateHandoffCodeParams
	consumed map[string]bool // hash kode yang sudah ditukar
}

func (s *storeStub) ListAccessibleModules(context.Context, sqlc.ListAccessibleModulesParams) ([]sqlc.ListAccessibleModulesRow, error) {
	return s.modules, nil
}

func (s *storeStub) CreateHandoffCode(_ context.Context, arg sqlc.CreateHandoffCodeParams) error {
	s.created = append(s.created, arg)
	return nil
}

// ConsumeHandoffCode meniru query: cocok hash + modul, belum dipakai, belum kedaluwarsa.
func (s *storeStub) ConsumeHandoffCode(_ context.Context, arg sqlc.ConsumeHandoffCodeParams) (string, error) {
	for _, c := range s.created {
		if c.CodeHash == arg.CodeHash && c.ModuleCode == arg.ModuleCode &&
			!s.consumed[c.CodeHash] && c.ExpiresAt.After(time.Now()) {
			s.consumed[c.CodeHash] = true
			return "rani@example.com", nil
		}
	}
	return "", sql.ErrNoRows
}

type issuerStub struct{ err error }

func (i issuerStub) IssueForEmail(_ context.Context, email, _ string) (auth_usecase.LoginResult, error) {
	if i.err != nil {
		return auth_usecase.LoginResult{}, i.err
	}
	return auth_usecase.LoginResult{AccessToken: "token-" + email, ExpiresIn: 3600}, nil
}

type auditStub struct{ events []audit_usecase.Event }

func (a *auditStub) Log(_ context.Context, e audit_usecase.Event) { a.events = append(a.events, e) }

func newTest(issuer TokenIssuer) (*Usecase, *storeStub, *auditStub) {
	store := &storeStub{
		modules: []sqlc.ListAccessibleModulesRow{
			{Code: "m3-partner", Name: "Manajemen Partner", AppUrl: "https://m3.araya.id"},
		},
		consumed: map[string]bool{},
	}
	audit := &auditStub{}
	return New(store, issuer, audit), store, audit
}

var acc = Account{UserID: 7, Name: "Rani", IP: "127.0.0.1"}

func TestHandoffMenolakModulYangTidakBolehDibuka(t *testing.T) {
	uc, store, _ := newTest(issuerStub{})
	_, err := uc.Handoff(context.Background(), acc, "m4-transaksi")
	if !errors.Is(err, ErrModuleNotAllowed) {
		t.Fatalf("ingin ErrModuleNotAllowed, dapat %v", err)
	}
	if len(store.created) != 0 {
		t.Fatal("kode tidak boleh dibuat")
	}
}

func TestHandoffMenyimpanHashBukanKodeAsli(t *testing.T) {
	uc, store, audit := newTest(issuerStub{})
	h, err := uc.Handoff(context.Background(), acc, "m3-partner")
	if err != nil {
		t.Fatal(err)
	}
	if len(store.created) != 1 {
		t.Fatalf("ingin 1 kode tersimpan, dapat %d", len(store.created))
	}
	saved := store.created[0]
	if saved.CodeHash == h.Code || saved.CodeHash != hashCode(h.Code) {
		t.Fatal("yang disimpan harus hash SHA-256 dari kode")
	}
	if saved.UserID != 7 || saved.ModuleCode != "m3-partner" {
		t.Fatalf("data kode salah: %+v", saved)
	}
	if want := "https://m3.araya.id/sso/callback?code="; !strings.HasPrefix(h.RedirectURL, want) {
		t.Fatalf("redirect_url salah: %s", h.RedirectURL)
	}
	if h.ExpiresIn != 60 || len(h.Code) < 40 {
		t.Fatalf("kode atau umur salah: %+v", h)
	}
	if len(audit.events) != 1 || audit.events[0].Type != "SSO_HANDOFF" {
		t.Fatalf("serah-terima harus tercatat di audit log: %+v", audit.events)
	}
}

func TestExchangeHanyaSekaliDanHarusModulYangSama(t *testing.T) {
	uc, _, _ := newTest(issuerStub{})
	h, err := uc.Handoff(context.Background(), acc, "m3-partner")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := uc.Exchange(context.Background(), h.Code, "m4-transaksi", ""); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("modul lain tidak boleh menukar kode, dapat %v", err)
	}
	res, err := uc.Exchange(context.Background(), h.Code, "m3-partner", "")
	if err != nil {
		t.Fatal(err)
	}
	if res.AccessToken != "token-rani@example.com" {
		t.Fatalf("token salah: %+v", res)
	}
	if _, err := uc.Exchange(context.Background(), h.Code, "m3-partner", ""); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("kode kedua kali harus ditolak, dapat %v", err)
	}
}

func TestExchangeMenolakKodeKosongDanAkunNonaktif(t *testing.T) {
	uc, _, _ := newTest(issuerStub{err: auth_usecase.ErrInvalidCredentials})
	if _, err := uc.Exchange(context.Background(), "", "m3-partner", ""); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("kode kosong harus ditolak, dapat %v", err)
	}
	h, err := uc.Handoff(context.Background(), acc, "m3-partner")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := uc.Exchange(context.Background(), h.Code, "m3-partner", ""); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("akun nonaktif harus ditolak sebagai kode tidak valid, dapat %v", err)
	}
}
