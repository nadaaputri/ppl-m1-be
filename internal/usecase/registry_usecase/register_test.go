package registry_usecase

import (
	"testing"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

func TestModuleAdminAlwaysPending(t *testing.T) {
	status, reviewer := initialStatus(false, true, 7)
	if status != sqlc.ReviewStatusPending || reviewer.Valid {
		t.Fatalf("ajuan admin modul harus pending, didapat %s", status)
	}
}

func TestEntryFormatError(t *testing.T) {
	valid := Entry{Slug: "partner.vendor.view", Name: "View", Description: "Lihat", Domain: "partner"}
	if message := entryFormatError(valid); message != "" {
		t.Fatal(message)
	}
	invalid := valid
	invalid.Slug = "partner.-vendor.view"
	if entryFormatError(invalid) == "" {
		t.Fatal("entitas diawali tanda hubung harus ditolak")
	}
}