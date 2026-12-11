package registry_usecase

import (
	"context"
	"errors"
	"strings"
	"testing"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

func testState() registryState {
	return registryState{
		domains: map[string]sqlc.ListRegistryDomainsRow{
			"logistics": {Code: "logistics", ModuleCode: "logistics-management", Status: sqlc.DomainStatusActive},
			"inventory": {Code: "inventory", ModuleCode: "logistics-management", Status: sqlc.DomainStatusSuspended},
			"billing":   {Code: "billing", ModuleCode: "sales-management", Status: sqlc.DomainStatusActive},
		},
		actions: map[string]sqlc.ReviewStatus{
			"dispatch":  sqlc.ReviewStatusApproved,
			"scan":      sqlc.ReviewStatusPending,
			"blacklist": sqlc.ReviewStatusRejected,
		},
		slugs: map[string]bool{"logistics.shipment.view": true},
	}
}

func entry(slug string) PermissionEntry {
	domain, _, _ := strings.Cut(slug, ".")
	return PermissionEntry{Slug: slug, Name: "Nama", Description: "Deskripsi", Domain: domain}
}

func payload(slugs ...string) RegisterInput {
	in := RegisterInput{Version: "1.0", Module: "logistics-management"}
	for _, slug := range slugs {
		in.Permissions = append(in.Permissions, entry(slug))
	}
	return in
}

func TestValidateEntries(t *testing.T) {
	tests := []struct {
		slug     string
		contain  string
		conflict bool
	}{
		{"logistics.shipment.create", "", false},
		{"logistics.shipment.view", "sudah terdaftar", true},
		{"inventory.stock.view", "ditangguhkan", false},
		{"billing.invoice.view", "milik modul sales-management", false},
		{"hr.employee.view", "belum terdaftar", false},
		{"logistics.shipment.blacklist", "sudah ditolak", false},
		{"logistics.shipment.remove", `"delete"`, false},
	}
	for _, tt := range tests {
		t.Run(tt.slug, func(t *testing.T) {
			err := validateEntries(payload(tt.slug), testState())
			if tt.contain == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			var pe *PayloadError
			if !errors.As(err, &pe) || pe.Conflict != tt.conflict {
				t.Fatalf("PayloadError conflict=%v diharapkan, didapat %v", tt.conflict, err)
			}
			if got := pe.Fields["permissions.0.slug"]; !strings.Contains(got, tt.contain) {
				t.Fatalf("pesan %q, diharapkan memuat %q", got, tt.contain)
			}
		})
	}
}

func TestValidateEntriesMemakaiIndexEntri(t *testing.T) {
	err := validateEntries(payload("logistics.a.view", "logistics.a.view"), testState())
	var pe *PayloadError
	if !errors.As(err, &pe) || len(pe.Fields) != 1 || pe.Fields["permissions.1.slug"] == "" {
		t.Fatalf("duplikat harus dilaporkan pada index 1: %v", err)
	}
}

func TestPlanRegistration(t *testing.T) {
	permissions, actions := planRegistration(payload(
		"logistics.shipment.create",   // standar
		"logistics.shipment.dispatch", // kustom disetujui
		"logistics.shipment.scan",     // kustom menunggu
		"logistics.shipment.track",    // kustom baru
		"logistics.parcel.track",      // aksi baru yang sama, diajukan sekali
	), testState(), true)

	want := []string{"approved", "approved", "pending", "pending", "pending"}
	for i, p := range permissions {
		if p.Status != want[i] {
			t.Fatalf("%s berstatus %s, diharapkan %s", p.Code, p.Status, want[i])
		}
	}
	if len(actions) != 1 || actions[0].Code != "track" || actions[0].Description != defaultActionDescription {
		t.Fatalf("aksi baru tidak sesuai: %+v", actions)
	}
}

func TestPlanRegistrationAdminModulSelaluMenunggu(t *testing.T) {
	permissions, actions := planRegistration(payload(
		"logistics.shipment.create",   // standar
		"logistics.shipment.dispatch", // kustom disetujui
		"logistics.shipment.track",    // kustom baru
	), testState(), false)
	for _, p := range permissions {
		if p.Status != "pending" {
			t.Fatalf("%s berstatus %s, ajuan admin modul harus pending", p.Code, p.Status)
		}
	}
	if len(actions) != 1 || actions[0].Code != "track" {
		t.Fatalf("aksi baru tetap harus diajukan: %+v", actions)
	}
}

func TestRegisterMenolakModulLain(t *testing.T) {
	own := "partner-management"
	_, err := New(&registryStub{}).Register(context.Background(), Actor{Module: &own},
		payload("logistics.shipment.create"))
	var ownership *OwnershipError
	if !errors.As(err, &ownership) {
		t.Fatalf("seharusnya OwnershipError, didapat %v", err)
	}
}

func TestDeletable(t *testing.T) {
	tests := []struct {
		name string
		row  sqlc.ListRegistryPermissionsByCodesRow
		ok   bool
	}{
		{"bebas", sqlc.ListRegistryPermissionsByCodesRow{ModuleCode: "sales-management"}, true},
		{"dipakai peran", sqlc.ListRegistryPermissionsByCodesRow{RoleCount: 2}, false},
		{"dipakai divisi", sqlc.ListRegistryPermissionsByCodesRow{DivisionCount: 1}, false},
		{"bawaan M1", sqlc.ListRegistryPermissionsByCodesRow{ModuleCode: builtinModule}, false},
	}
	for _, tt := range tests {
		if err := deletable(tt.row); (err == nil) != tt.ok {
			t.Fatalf("%s: %v", tt.name, err)
		}
	}
}
