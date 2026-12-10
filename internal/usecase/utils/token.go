package utils

import (
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID       int32    `json:"user_id"`
	Name         string   `json:"name"`
	Role         string   `json:"role"`
	Permissions  []string `json:"permissions"`
	Division     *string  `json:"division"`
	PartnerID    *int32   `json:"partner_id"`
	UnitUsahaID  *int32   `json:"unit_usaha_id"`
	IsSuperAdmin bool     `json:"is_super_admin"`
	// Module adalah kode modul bila akun admin modul. Diisi ulang dari database pada
	// setiap permintaan, jadi tidak ikut ditandatangani di token.
	Module *string `json:"module,omitempty"`
	jwt.RegisteredClaims
}

type TokenMaker struct {
	secret []byte
	issuer string
	ttl    time.Duration
}

func NewTokenMaker(secret, issuer string, ttl time.Duration) *TokenMaker {
	return &TokenMaker{secret: []byte(secret), issuer: issuer, ttl: ttl}
}

func (m *TokenMaker) TTL() time.Duration {
	return m.ttl
}

func (m *TokenMaker) Generate(c Claims) (string, error) {
	jti, err := newTokenID()
	if err != nil {
		return "", err
	}
	now := time.Now()
	c.ID = jti
	c.Issuer = m.issuer
	c.IssuedAt = jwt.NewNumericDate(now)
	c.ExpiresAt = jwt.NewNumericDate(now.Add(m.ttl))
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(m.secret)
}

func newTokenID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (m *TokenMaker) Parse(raw string) (*Claims, error) {
	claims := &Claims{}
	_, err := jwt.ParseWithClaims(raw, claims, m.keyFunc,
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithIssuer(m.issuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, err
	}
	return claims, nil
}

func (m *TokenMaker) keyFunc(_ *jwt.Token) (any, error) {
	return m.secret, nil
}
