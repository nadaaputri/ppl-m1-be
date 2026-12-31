package registry_usecase

import (
	"errors"
	"strings"
	"testing"
)

func ptr(s string) *string { return &s }

func TestNormalizeAppURLValid(t *testing.T) {
	cases := map[string]string{
		"":                       "",
		"   ":                    "",
		"https://m3.araya.id":    "https://m3.araya.id",
		"https://m3.araya.id/":   "https://m3.araya.id",
		" https://m3.araya.id/ ": "https://m3.araya.id",
		"http://localhost:5174":  "http://localhost:5174",
		"http://127.0.0.1:5174/": "http://127.0.0.1:5174",
	}
	for in, want := range cases {
		got, err := normalizeAppURL(ptr(in))
		if err != nil || got != want {
			t.Errorf("%q: dapat (%q, %v), mau %q", in, got, err, want)
		}
	}
}

func TestNormalizeAppURLNil(t *testing.T) {
	if got, err := normalizeAppURL(nil); got != "" || err != nil {
		t.Fatalf("nil harus kosong tanpa error, dapat (%q, %v)", got, err)
	}
}

func TestNormalizeAppURLInvalid(t *testing.T) {
	long := "https://" + strings.Repeat("a", 250) + ".id"
	for _, in := range []string{
		"m3.araya.id", "https://", "ftp://m3.araya.id", "http://m3.araya.id",
		"https://m3.araya.id?x=1", "https://m3.araya.id#a", "https://u:p@m3.araya.id", long,
	} {
		var fe *FieldError
		_, err := normalizeAppURL(ptr(in))
		if !errors.As(err, &fe) || fe.Field != "app_url" {
			t.Errorf("%q harus ditolak dengan FieldError app_url, dapat %v", in, err)
		}
	}
}