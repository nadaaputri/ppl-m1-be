package registry_usecase

import (
	"net/url"
	"strings"
	"unicode/utf8"
)

func normalizeAppURL(raw *string) (string, error) {
	if raw == nil {
		return "", nil
	}
	s := strings.TrimRight(strings.TrimSpace(*raw), "/")
	if s == "" {
		return "", nil
	}
	if err := appURLError(s); err != nil {
		return "", err
	}
	return s, nil
}

func appURLError(s string) error {
	if utf8.RuneCountInString(s) > 255 {
		return &FieldError{"app_url", "Alamat aplikasi maksimal 255 karakter"}
	}
	u, err := url.Parse(s)
	if err != nil || !completeURL(u, s) {
		return &FieldError{"app_url", "Alamat aplikasi harus berupa URL lengkap, misalnya https://m3.araya.id"}
	}
	if !secureScheme(u) {
		return &FieldError{"app_url", "Alamat aplikasi harus memakai https (http hanya untuk localhost)"}
	}
	return nil
}

func completeURL(u *url.URL, raw string) bool {
	return u.Scheme != "" && u.Host != "" && u.User == nil && !strings.ContainsAny(raw, "?#")
}

func secureScheme(u *url.URL) bool {
	if u.Scheme == "https" {
		return true
	}
	host := u.Hostname()
	return u.Scheme == "http" && (host == "localhost" || host == "127.0.0.1")
}