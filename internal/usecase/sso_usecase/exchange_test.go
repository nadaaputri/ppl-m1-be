package sso_usecase

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"ppl-m1-be/internal/usecase/auth_usecase"
)

type issuerStub struct {
	res    auth_usecase.LoginResult
	err    error
	email  string
	ip     string
	called bool
}

func (s *issuerStub) IssueForEmail(_ context.Context, email, ip string) (auth_usecase.LoginResult, error) {
	s.called, s.email, s.ip = true, email, ip
	return s.res, s.err
}

func exchangeInput() ExchangeInput {
	return ExchangeInput{Code: "kode-rahasia", Module: "m3", IP: "10.0.0.1"}
}

func TestExchangeIssuesTokenForConsumedCode(t *testing.T) {
	store := &storeStub{consumeEmail: "rani@araya.id"}
	issuer := &issuerStub{res: auth_usecase.LoginResult{AccessToken: "jwt", ExpiresIn: 28800}}
	res, err := New(store).WithIssuer(issuer).Exchange(context.Background(), exchangeInput())
	if err != nil || res.AccessToken != "jwt" || len(store.consumed) != 1 {
		t.Fatalf("hasil tidak sesuai: %+v %v", res, err)
	}
	if got := store.consumed[0]; got.CodeHash != hashCode("kode-rahasia") || got.ModuleCode != "m3" {
		t.Fatalf("yang dikirim ke query harus hash dan modul: %+v", got)
	}
	if issuer.email != "rani@araya.id" || issuer.ip != "10.0.0.1" {
		t.Fatalf("token harus diterbitkan untuk email pemilik kode: %+v", issuer)
	}
}

func TestExchangeUnknownCodeIsInvalidAndSkipsIssuer(t *testing.T) {
	issuer := &issuerStub{}
	uc := New(&storeStub{consumeErr: sql.ErrNoRows}).WithIssuer(issuer)
	_, err := uc.Exchange(context.Background(), exchangeInput())
	if !errors.Is(err, ErrInvalidHandoffCode) || issuer.called {
		t.Fatalf("kode tak dikenal harus ditolak tanpa menerbitkan token: %v", err)
	}
}

func TestExchangeInactiveAccountLooksLikeInvalidCode(t *testing.T) {
	issuer := &issuerStub{err: auth_usecase.ErrInvalidCredentials}
	uc := New(&storeStub{consumeEmail: "rani@araya.id"}).WithIssuer(issuer)
	if _, err := uc.Exchange(context.Background(), exchangeInput()); !errors.Is(err, ErrInvalidHandoffCode) {
		t.Fatalf("akun nonaktif harus dijawab sama dengan kode salah, didapat %v", err)
	}
}

func TestExchangePassesThroughUnexpectedErrors(t *testing.T) {
	boom := errors.New("db mati")
	if _, err := New(&storeStub{consumeErr: boom}).Exchange(context.Background(), exchangeInput()); !errors.Is(err, boom) {
		t.Fatalf("error store harus diteruskan, didapat %v", err)
	}
	uc := New(&storeStub{consumeEmail: "a@b.id"}).WithIssuer(&issuerStub{err: boom})
	if _, err := uc.Exchange(context.Background(), exchangeInput()); !errors.Is(err, boom) {
		t.Fatalf("error issuer harus diteruskan, didapat %v", err)
	}
}