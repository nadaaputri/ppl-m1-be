package registry_usecase

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// Sama dengan CHECK constraint di tabel permissions.
var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*(\.[a-z0-9]+(-[a-z0-9]+)*){2}$`)

func entryFormatError(e Entry) string {
	if len(e.Slug) > 100 || !slugPattern.MatchString(e.Slug) {
		return "Slug harus berformat domain.entitas.aksi (huruf kecil, angka, tanda hubung)"
	}
	parts := strings.Split(e.Slug, ".")
	switch {
	case parts[0] != e.Domain:
		return "Field domain tidak sama dengan segmen pertama slug"
	case len(parts[2]) > 30:
		return "Kode aksi maksimal 30 karakter"
	case nameError(e.Name) != nil:
		return "Nama wajib diisi, maksimal 100 karakter"
	case strings.TrimSpace(e.Description) == "" || utf8.RuneCountInString(e.Description) > 255:
		return "Deskripsi wajib diisi, maksimal 255 karakter"
	case utf8.RuneCountInString(e.ActionDescription) > 255:
		return "Arti aksi maksimal 255 karakter"
	}
	return ""
}

func actionOf(slug string) string {
	return slug[strings.LastIndex(slug, ".")+1:]
}