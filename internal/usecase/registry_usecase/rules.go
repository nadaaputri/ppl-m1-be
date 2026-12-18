package registry_usecase

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	kebabCode     = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	moduleLike    = regexp.MustCompile(`^m\d+$`)
	serviceSuffix = regexp.MustCompile(`-(service|svc|api|app|fe|be|frontend|backend|repo|module)$`)
	domainAliases = map[string]string{"auth": "iam", "tenant": "organization", "finance": "billing", "catalog": "storefront"}
)

func codeError(code string) error {
	if len(code) > 30 || !kebabCode.MatchString(code) {
		return &FieldError{"code", "Hanya huruf kecil, angka, dan tanda hubung di tengah, maksimal 30 karakter"}
	}
	return nil
}

func nameError(name string) error {
	length := utf8.RuneCountInString(strings.TrimSpace(name))
	if length == 0 || length > 100 {
		return &FieldError{"name", "Nama wajib diisi, maksimal 100 karakter"}
	}
	return nil
}

func domainCodeError(code string) error {
	if err := codeError(code); err != nil {
		return err
	}
	if moduleLike.MatchString(code) || serviceSuffix.MatchString(code) {
		return &FieldError{"code", "Gunakan nama domain bisnis, bukan kode modul atau nama layanan"}
	}
	if canonical, ok := domainAliases[code]; ok {
		return &FieldError{"code", "Kode ini alias, gunakan domain " + canonical}
	}
	return nil
}