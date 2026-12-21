package registry_usecase

import (
	"database/sql"
	"net/url"
	"strings"
)

const MaxAppURLLength = 255

// normalizeAppURL memeriksa alamat aplikasi modul. Hanya origin (skema + host + path dasar)
// yang diterima: tanpa query, fragmen, atau kredensial, karena M1 menambahkan sendiri
// path serah-terima login di belakangnya. http hanya untuk localhost agar uji lokal bisa jalan.
func normalizeAppURL(raw *string) (sql.NullString, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return sql.NullString{}, nil
	}
	value := strings.TrimRight(strings.TrimSpace(*raw), "/")
	if len(value) > MaxAppURLLength {
		return sql.NullString{}, &FieldError{"app_url", "Alamat aplikasi maksimal 255 karakter"}
	}
	u, err := url.Parse(value)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return sql.NullString{}, &FieldError{"app_url",
			"Alamat aplikasi harus berupa URL lengkap, misalnya https://m3.araya.id"}
	}
	local := u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1"
	if u.Scheme != "https" && !(u.Scheme == "http" && local) {
		return sql.NullString{}, &FieldError{"app_url",
			"Alamat aplikasi harus memakai https (http hanya untuk localhost)"}
	}
	return sql.NullString{String: value, Valid: true}, nil
}
