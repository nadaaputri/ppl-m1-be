package sso_usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/url"
	"time"

	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

const (
	codeBytes    = 32
	codeTTL      = 60 * time.Second
	callbackPath = "/sso/callback"
)

var ErrModuleNotAllowed = errors.New("modul tidak dapat dibuka oleh akun ini")

type HandoffInput struct {
	UserID int32
	Module string
	IP     string
}

type HandoffResult struct {
	Code        string
	ExpiresIn   int
	RedirectURL string
}

func (u *Usecase) Handoff(ctx context.Context, in HandoffInput) (HandoffResult, error) {
	mod, err := u.allowedModule(ctx, in.UserID, in.Module)
	if err != nil {
		return HandoffResult{}, err
	}
	code, err := newCode()
	if err != nil {
		return HandoffResult{}, err
	}
	err = u.store.CreateHandoffCode(ctx, sqlc.CreateHandoffCodeParams{
		CodeHash: hashCode(code), UserID: in.UserID, ModuleCode: mod.Code,
		ExpiresAt: u.now().Add(codeTTL), IpAddress: utils.NullText(in.IP),
	})
	if err != nil {
		return HandoffResult{}, err
	}
	return HandoffResult{Code: code, ExpiresIn: int(codeTTL.Seconds()), RedirectURL: redirectURL(mod.AppUrl, code)}, nil
}

func (u *Usecase) allowedModule(ctx context.Context, userID int32, code string) (sqlc.ListAccessibleModulesRow, error) {
	rows, err := u.store.ListAccessibleModules(ctx, userID)
	if err != nil {
		return sqlc.ListAccessibleModulesRow{}, err
	}
	for _, r := range rows {
		if r.Code == code {
			return r, nil
		}
	}
	return sqlc.ListAccessibleModulesRow{}, ErrModuleNotAllowed
}

func newCode() (string, error) {
	buf := make([]byte, codeBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func hashCode(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}

func redirectURL(appURL, code string) string {
	return appURL + callbackPath + "?code=" + url.QueryEscape(code)
}