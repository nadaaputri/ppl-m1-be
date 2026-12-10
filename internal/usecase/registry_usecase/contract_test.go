package registry_usecase

import (
	"strings"
	"testing"
)

func TestStandardActionsBerjumlah25TanpaDuplikat(t *testing.T) {
	if len(StandardActions) != 25 || len(standardActionSet) != 25 {
		t.Fatalf("aksi standar harus 25 dan unik, didapat %d/%d",
			len(StandardActions), len(standardActionSet))
	}
	for synonym := range actionSynonyms {
		if IsStandardAction(synonym) {
			t.Fatalf("sinonim %q tidak boleh menjadi aksi standar", synonym)
		}
	}
}

// Contoh dari tabel kontrak Bagian 2.4.
func TestParseSlug(t *testing.T) {
	tests := []struct {
		slug  string
		valid bool
	}{
		{"iam.user.view", true},
		{"organization.business-unit.create", true},
		{"partner.vendor.verify", true},
		{"M1.user.view", false},
		{"partner.vendor_list.view", false},
		{"partner.vendor.view.detail", false},
		{"partner vendor view", false},
		{"partner..view", false},
		{"partner/vendor/view", false},
		{"", false},
		{"a." + strings.Repeat("b", MaxSlugLength) + ".view", false},
	}
	for _, tt := range tests {
		t.Run(tt.slug, func(t *testing.T) {
			_, problems := ParseSlug(tt.slug)
			if (len(problems) == 0) != tt.valid {
				t.Fatalf("valid=%v diharapkan, masalah: %v", tt.valid, problems)
			}
		})
	}
}

func TestParseSlugMemecahSegmen(t *testing.T) {
	got, problems := ParseSlug("billing.invoice.create")
	want := Slug{Domain: "billing", Entity: "invoice", Action: "create"}
	if len(problems) > 0 || got != want {
		t.Fatalf("hasil %+v %v, diharapkan %+v", got, problems, want)
	}
}

// Contoh dari tabel kontrak Bagian 3.3.
func TestDomainCodeProblem(t *testing.T) {
	tests := []struct {
		code    string
		contain string
	}{
		{"logistics", ""},
		{"human-resource", ""},
		{"Logistik", "huruf kecil"},
		{"logistics_", "underscore"},
		{"-logistics", "tanda hubung"},
		{"m3", "kode modul"},
		{"finance-service", "repositori"},
		{"auth", `"iam"`},
		{"catalog", `"storefront"`},
		{strings.Repeat("a", MaxCodeLength+1), "maksimal"},
		{"", "wajib diisi"},
	}
	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			got := DomainCodeProblem(tt.code)
			if tt.contain == "" && got != "" || !strings.Contains(got, tt.contain) {
				t.Fatalf("pesan %q, diharapkan memuat %q", got, tt.contain)
			}
		})
	}
}

func TestCustomActionCodeProblem(t *testing.T) {
	tests := []struct {
		code    string
		contain string
	}{
		{"dispatch", ""},
		{"blacklist", ""},
		{"remove", `"delete"`},
		{"view", "kosakata standar"},
		{"Dispatch", "huruf kecil"},
	}
	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			got := CustomActionCodeProblem(tt.code)
			if tt.contain == "" && got != "" || !strings.Contains(got, tt.contain) {
				t.Fatalf("pesan %q, diharapkan memuat %q", got, tt.contain)
			}
		})
	}
}

func TestSlugActionProblem(t *testing.T) {
	if got := SlugActionProblem("view"); got != "" {
		t.Fatalf("aksi standar harus lolos, didapat %q", got)
	}
	if got := SlugActionProblem("dispatch"); got != "" {
		t.Fatalf("calon aksi kustom harus lolos pemeriksaan sintaks, didapat %q", got)
	}
	if got := SlugActionProblem("read"); !strings.Contains(got, `"view"`) {
		t.Fatalf("sinonim harus ditolak dengan saran view, didapat %q", got)
	}
}

func TestUnregisteredDomainMessage(t *testing.T) {
	if got := UnregisteredDomainMessage("finance"); !strings.Contains(got, `"billing"`) {
		t.Fatalf("alias harus menyarankan billing, didapat %q", got)
	}
	if got := UnregisteredDomainMessage("logistics"); !strings.Contains(got, "belum terdaftar") {
		t.Fatalf("pesan domain belum terdaftar salah: %q", got)
	}
}

func TestEntryProblems(t *testing.T) {
	valid := PermissionEntry{
		Slug: "partner.vendor.verify", Name: "Verify Vendor",
		Description: "Melakukan verifikasi data vendor", Domain: "partner",
	}
	tests := []struct {
		name    string
		modify  func(*PermissionEntry)
		seen    map[string]bool
		contain string
	}{
		{"valid", func(*PermissionEntry) {}, nil, ""},
		{"sinonim", func(e *PermissionEntry) { e.Slug = "partner.vendor.remove" }, nil, `"delete"`},
		{"name kosong", func(e *PermissionEntry) { e.Name = "  " }, nil, "name wajib diisi"},
		{"description kosong", func(e *PermissionEntry) { e.Description = "" }, nil, "description wajib diisi"},
		{"domain kosong", func(e *PermissionEntry) { e.Domain = "" }, nil, "domain wajib diisi"},
		{"domain beda", func(e *PermissionEntry) { e.Domain = "billing" }, nil, "segmen pertama"},
		{"duplikat", func(*PermissionEntry) {}, map[string]bool{"partner.vendor.verify": true}, "duplikat"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry := valid
			tt.modify(&entry)
			got := JoinProblems(EntryProblems(entry, tt.seen))
			if tt.contain == "" && got != "" || !strings.Contains(got, tt.contain) {
				t.Fatalf("pesan %q, diharapkan memuat %q", got, tt.contain)
			}
		})
	}
}
