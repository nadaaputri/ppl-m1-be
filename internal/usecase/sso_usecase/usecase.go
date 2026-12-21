// Package sso_usecase menangani pengalih modul: daftar modul yang boleh dibuka akun dan
// serah-terima login ke aplikasi modul lain lewat kode sekali pakai.
//
// Alur: frontend M1 meminta kode (Handoff) lalu membuka app_url/sso/callback?code=...
// Aplikasi modul tujuan menukar kode itu (Exchange) dengan token M1 baru. Token tidak
// pernah ditaruh di URL; kode berumur pendek, hanya bisa dipakai sekali, dan disimpan
// sebagai hash.
package sso_usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/url"
	"time"

	"ppl-m1-be/internal/usecase/audit_usecase"
	"ppl-m1-be/internal/usecase/auth_usecase"
	"ppl-m1-be/internal/usecase/repository/sqlc"
)

// CodeTTL adalah umur kode serah-terima: cukup untuk satu redirect, terlalu singkat untuk dicuri.
const CodeTTL = 60 * time.Second

// CallbackPath adalah path di aplikasi modul tujuan yang menerima kode.
const CallbackPath = "/sso/callback"

var (
	ErrModuleNotAllowed = errors.New("modul tidak tersedia untuk akun ini")
	ErrInvalidCode      = errors.New("kode serah-terima tidak valid atau kedaluwarsa")
)

type Store interface {
	ListAccessibleModules(context.Context, sqlc.ListAccessibleModulesParams) ([]sqlc.ListAccessibleModulesRow, error)
	CreateHandoffCode(context.Context, sqlc.CreateHandoffCodeParams) error
	ConsumeHandoffCode(context.Context, sqlc.ConsumeHandoffCodeParams) (string, error)
}

// TokenIssuer menerbitkan token M1 untuk akun yang identitasnya sudah terbukti.
type TokenIssuer interface {
	IssueForEmail(ctx context.Context, email, ip string) (auth_usecase.LoginResult, error)
}

type Usecase struct {
	store  Store
	issuer TokenIssuer
	audit  audit_usecase.Logger
	now    func() time.Time
}

func New(store Store, issuer TokenIssuer, audit audit_usecase.Logger) *Usecase {
	return &Usecase{store: store, issuer: issuer, audit: audit, now: time.Now}
}

type Account struct {
	UserID       int32
	Name         string
	IsSuperAdmin bool
	IP           string
}

type Module struct {
	Code   string
	Name   string
	AppURL string
}

type Handoff struct {
	Code        string
	ExpiresIn   int
	RedirectURL string
}

// Modules mengembalikan modul yang boleh dibuka akun lewat pengalih modul.
func (u *Usecase) Modules(ctx context.Context, acc Account) ([]Module, error) {
	rows, err := u.store.ListAccessibleModules(ctx, sqlc.ListAccessibleModulesParams{
		UserID: acc.UserID, IsSuperAdmin: acc.IsSuperAdmin,
	})
	if err != nil {
		return nil, err
	}
	modules := make([]Module, 0, len(rows))
	for _, row := range rows {
		modules = append(modules, Module{Code: row.Code, Name: row.Name, AppURL: row.AppUrl})
	}
	return modules, nil
}

// Handoff membuat kode sekali pakai untuk membuka modul tujuan. Hak akses ke modul
// diperiksa di sini, bukan hanya di frontend.
func (u *Usecase) Handoff(ctx context.Context, acc Account, moduleCode string) (Handoff, error) {
	modules, err := u.Modules(ctx, acc)
	if err != nil {
		return Handoff{}, err
	}
	target, ok := findModule(modules, moduleCode)
	if !ok {
		return Handoff{}, ErrModuleNotAllowed
	}
	code, err := randomCode()
	if err != nil {
		return Handoff{}, err
	}
	err = u.store.CreateHandoffCode(ctx, sqlc.CreateHandoffCodeParams{
		CodeHash: hashCode(code), UserID: acc.UserID, ModuleCode: target.Code,
		ExpiresAt: u.now().Add(CodeTTL),
	})
	if err != nil {
		return Handoff{}, err
	}
	u.audit.Log(ctx, audit_usecase.Event{
		Type: "SSO_HANDOFF", UserID: acc.UserID, ActorName: acc.Name, IP: acc.IP,
		Resource: "auth", NewValue: map[string]string{"module": target.Code},
	})
	return Handoff{
		Code:        code,
		ExpiresIn:   int(CodeTTL.Seconds()),
		RedirectURL: target.AppURL + CallbackPath + "?code=" + url.QueryEscape(code),
	}, nil
}

// Exchange menukar kode dengan token M1. Modul tujuan wajib menyebut kodenya sendiri,
// sehingga kode yang dibuat untuk M3 tidak bisa ditukar oleh aplikasi M4.
func (u *Usecase) Exchange(ctx context.Context, code, moduleCode, ip string) (auth_usecase.LoginResult, error) {
	if code == "" || moduleCode == "" {
		return auth_usecase.LoginResult{}, ErrInvalidCode
	}
	email, err := u.store.ConsumeHandoffCode(ctx, sqlc.ConsumeHandoffCodeParams{
		CodeHash: hashCode(code), ModuleCode: moduleCode,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return auth_usecase.LoginResult{}, ErrInvalidCode
	}
	if err != nil {
		return auth_usecase.LoginResult{}, err
	}
	result, err := u.issuer.IssueForEmail(ctx, email, ip)
	if errors.Is(err, auth_usecase.ErrInvalidCredentials) {
		// Akun dinonaktifkan di antara pembuatan dan penukaran kode.
		return auth_usecase.LoginResult{}, ErrInvalidCode
	}
	return result, err
}

func findModule(modules []Module, code string) (Module, bool) {
	for _, m := range modules {
		if m.Code == code {
			return m, true
		}
	}
	return Module{}, false
}

func randomCode() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func hashCode(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}
