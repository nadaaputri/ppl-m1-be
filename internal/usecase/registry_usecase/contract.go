package registry_usecase

// Aturan Kontrak Standar Slug Hak Akses (RBAC) v1.2, lihat
// docs-sistem/kontrak-standar-fitur-hak-akses.md. Fungsi di sini murni (tanpa
// database) dan wajib sama dengan src/features/permissions/contract.ts di
// frontend. Pemeriksaan yang butuh data (domain terdaftar, kepemilikan, status
// aksi kustom, slug sudah ada) dilakukan usecase registry.
//
// Setiap fungsi mengembalikan pesan galat berbahasa Indonesia; string kosong
// atau slice kosong berarti valid.

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	ContractVersion      = "1.0"
	MaxCodeLength        = 30
	MaxSlugLength        = 100
	MaxNameLength        = 100
	MaxDescriptionLength = 255
)

var (
	slugPattern       = regexp.MustCompile(`^[a-z0-9-]+\.[a-z0-9-]+\.[a-z0-9-]+$`)
	kebabPattern      = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	moduleCodePattern = regexp.MustCompile(`^m\d+$`)
	serviceSuffix     = regexp.MustCompile(`-(service|svc|api|app|fe|be|frontend|backend|repo|module)$`)
	upperPattern      = regexp.MustCompile(`[A-Z]`)
	spacePattern      = regexp.MustCompile(`\s`)
	specialPattern    = regexp.MustCompile(`[^A-Za-z0-9.\-_\s]`)
)

// StandardActions adalah 25 aksi standar yang langsung disetujui (Bagian 2.5.1).
var StandardActions = []StandardAction{
	{"view", "Melihat atau membaca data"},
	{"create", "Membuat data atau entitas baru"},
	{"edit", "Mengubah data yang sudah ada"},
	{"delete", "Menghapus data"},
	{"manage", "Mengelola keseluruhan operasi entitas"},
	{"verify", "Verifikasi data atau status"},
	{"suspend", "Menangguhkan akses atau aktivitas"},
	{"activate", "Mengaktifkan akun, layanan, atau entitas"},
	{"deactivate", "Menonaktifkan akun, layanan, atau entitas"},
	{"approve", "Memberikan persetujuan"},
	{"reject", "Menolak permintaan atau pengajuan"},
	{"submit", "Mengirimkan data atau pengajuan"},
	{"update", "Memperbarui informasi atau status"},
	{"export", "Mengekspor data"},
	{"import", "Mengimpor data"},
	{"pay", "Melakukan pembayaran"},
	{"checkout", "Melakukan proses checkout"},
	{"cancel", "Membatalkan transaksi atau permintaan"},
	{"assign", "Menetapkan atau memberikan penugasan"},
	{"revoke", "Mencabut akses, hak, atau penugasan"},
	{"restore", "Memulihkan data atau entitas"},
	{"download", "Mengunduh berkas atau dokumen"},
	{"upload", "Mengunggah berkas atau dokumen"},
	{"publish", "Mempublikasikan konten atau layanan"},
	{"archive", "Mengarsipkan data"},
}

// Sinonim yang selalu ditolak beserta aksi standarnya (Bagian 2.5.2).
var actionSynonyms = map[string]string{
	"read": "view", "list": "view", "show": "view", "get": "view",
	"detail": "view", "see": "view", "search": "view",
	"add": "create", "new": "create", "insert": "create",
	"remove": "delete", "destroy": "delete", "erase": "delete",
	"modify": "edit", "change": "edit",
	"accept":  "approve",
	"decline": "reject", "deny": "reject",
	"send":   "submit",
	"enable": "activate", "disable": "deactivate",
	"grant": "assign", "unassign": "revoke",
}

// Alias domain referensi yang tidak boleh didaftarkan (Bagian 3.3 no. 4).
var domainAliases = map[string]string{
	"auth": "iam", "tenant": "organization", "finance": "billing", "catalog": "storefront",
}

var standardActionSet = func() map[string]bool {
	set := make(map[string]bool, len(StandardActions))
	for _, a := range StandardActions {
		set[a.Code] = true
	}
	return set
}()

func IsStandardAction(code string) bool {
	return standardActionSet[code]
}

// SynonymOf mengembalikan aksi standar pengganti bila action adalah sinonim terlarang.
func SynonymOf(action string) (string, bool) {
	standard, ok := actionSynonyms[action]
	return standard, ok
}

// CodeProblem memeriksa aturan bersama kode domain, aksi kustom, dan modul (Bagian 2.3).
func CodeProblem(code, label string) string {
	switch {
	case strings.TrimSpace(code) == "":
		return label + " wajib diisi"
	case upperPattern.MatchString(code):
		return label + " wajib huruf kecil"
	case strings.Contains(code, "_"):
		return label + " memakai tanda hubung (-), bukan underscore"
	case !kebabPattern.MatchString(code):
		return label + " hanya huruf kecil, angka, dan tanda hubung (tidak di awal/akhir)"
	case len(code) > MaxCodeLength:
		return fmt.Sprintf("%s maksimal %d karakter", label, MaxCodeLength)
	}
	return ""
}

// DomainCodeProblem memeriksa kode domain baru (Bagian 3.3 no. 1–4).
// Aturan no. 5 (sudah dimiliki modul lain) diperiksa terhadap database.
func DomainCodeProblem(code string) string {
	if problem := CodeProblem(code, "Kode domain"); problem != "" {
		return problem
	}
	if moduleCodePattern.MatchString(code) {
		return fmt.Sprintf("%q adalah kode modul; gunakan nama domain bisnis, mis. logistics", code)
	}
	if serviceSuffix.MatchString(code) {
		return "Jangan memakai nama repositori/layanan; gunakan nama fungsi bisnis"
	}
	if canonical, ok := domainAliases[code]; ok {
		return fmt.Sprintf("%q adalah alias dari domain %q; gunakan %q", code, canonical, canonical)
	}
	return ""
}

// UnregisteredDomainMessage adalah pesan untuk slug yang domainnya belum terdaftar,
// dengan saran bila domain itu alias atau kode modul.
func UnregisteredDomainMessage(domain string) string {
	if canonical, ok := domainAliases[domain]; ok {
		return fmt.Sprintf("%q adalah alias; gunakan domain %q", domain, canonical)
	}
	if moduleCodePattern.MatchString(domain) {
		return fmt.Sprintf("%q adalah kode modul; gunakan domain bisnis", domain)
	}
	return fmt.Sprintf("Domain %q belum terdaftar; daftarkan dulu di tab Domain", domain)
}

// CustomActionCodeProblem memeriksa usulan aksi kustom (Bagian 2.5.4).
// Aksi kustom yang sudah ada (apa pun statusnya) diperiksa terhadap database.
func CustomActionCodeProblem(code string) string {
	if standard, ok := SynonymOf(code); ok {
		return fmt.Sprintf("%q adalah sinonim; gunakan aksi standar %q", code, standard)
	}
	if problem := CodeProblem(code, "Kode aksi"); problem != "" {
		return problem
	}
	if IsStandardAction(code) {
		return fmt.Sprintf("%q sudah ada di kosakata standar", code)
	}
	return ""
}

// SlugActionProblem memeriksa segmen aksi pada slug. Aksi standar selalu lolos;
// status aksi kustom (approved/pending/rejected/baru) diperiksa terhadap database.
func SlugActionProblem(action string) string {
	if IsStandardAction(action) {
		return ""
	}
	if standard, ok := SynonymOf(action); ok {
		return fmt.Sprintf("Aksi %q adalah sinonim; gunakan aksi standar %q", action, standard)
	}
	return CodeProblem(action, "Aksi")
}

// ParseSlug memeriksa sintaks slug (Bagian 2.2–2.3) lalu memecahnya menjadi tiga segmen.
func ParseSlug(slug string) (Slug, []string) {
	if strings.TrimSpace(slug) == "" {
		return Slug{}, []string{"Slug wajib diisi"}
	}
	problems := slugSyntaxProblems(slug)
	if len(problems) > 0 {
		return Slug{}, problems
	}
	parts := strings.Split(slug, ".")
	return Slug{Domain: parts[0], Entity: parts[1], Action: parts[2]}, nil
}

func slugSyntaxProblems(slug string) []string {
	var problems []string
	if spacePattern.MatchString(slug) {
		problems = append(problems, "Mengandung spasi")
	}
	if upperPattern.MatchString(slug) {
		problems = append(problems, "Mengandung huruf kapital; wajib lowercase")
	}
	if strings.Contains(slug, "_") {
		problems = append(problems, "Mengandung underscore; pisahkan kata dengan tanda hubung (-)")
	}
	if specialPattern.MatchString(slug) {
		problems = append(problems, "Mengandung karakter khusus selain titik dan tanda hubung")
	}
	problems = append(problems, segmentProblems(slug)...)
	if len(problems) == 0 && !slugPattern.MatchString(slug) {
		problems = append(problems, "Tidak lolos regex validasi")
	}
	if len(slug) > MaxSlugLength {
		problems = append(problems, fmt.Sprintf("Slug maksimal %d karakter", MaxSlugLength))
	}
	return problems
}

func segmentProblems(slug string) []string {
	segments := strings.Split(slug, ".")
	if len(segments) != 3 {
		return []string{fmt.Sprintf(
			"Harus tepat tiga segmen domain.entitas.aksi (ditemukan %d)", len(segments))}
	}
	if slices.Contains(segments, "") {
		return []string{"Segmen tidak boleh kosong"}
	}
	return nil
}

// EntryProblems memeriksa satu entri payload tanpa database (Bagian 5.3 no. 1–3 dan
// duplikasi di dalam payload). seen berisi slug entri sebelumnya pada payload yang sama.
func EntryProblems(e PermissionEntry, seen map[string]bool) []string {
	slug, problems := ParseSlug(e.Slug)
	if len(problems) == 0 {
		if problem := SlugActionProblem(slug.Action); problem != "" {
			problems = append(problems, problem)
		}
	}
	problems = append(problems, metadataProblems(e)...)
	if problem := domainFieldProblem(e.Domain, slug.Domain); problem != "" {
		problems = append(problems, problem)
	}
	if seen[e.Slug] {
		problems = append(problems, "Slug duplikat di dalam payload")
	}
	return problems
}

func metadataProblems(e PermissionEntry) []string {
	var problems []string
	problems = appendTextProblem(problems, "name", e.Name, MaxNameLength)
	problems = appendTextProblem(problems, "description", e.Description, MaxDescriptionLength)
	if utf8.RuneCountInString(e.ActionDescription) > MaxDescriptionLength {
		problems = append(problems, fmt.Sprintf("action_description maksimal %d karakter", MaxDescriptionLength))
	}
	return problems
}

func appendTextProblem(problems []string, field, value string, max int) []string {
	if strings.TrimSpace(value) == "" {
		return append(problems, field+" wajib diisi")
	}
	if utf8.RuneCountInString(value) > max {
		return append(problems, fmt.Sprintf("%s maksimal %d karakter", field, max))
	}
	return problems
}

// slugDomain kosong bila sintaks slug tidak valid; perbandingan dilewati.
func domainFieldProblem(domain, slugDomain string) string {
	if strings.TrimSpace(domain) == "" {
		return "domain wajib diisi"
	}
	if slugDomain != "" && domain != slugDomain {
		return fmt.Sprintf("Field domain %q tidak sama dengan segmen pertama slug", domain)
	}
	return ""
}

// JoinProblems menggabungkan beberapa pesan untuk satu entri (catatan backend Bagian 7.3).
func JoinProblems(problems []string) string {
	return strings.Join(problems, "; ")
}
