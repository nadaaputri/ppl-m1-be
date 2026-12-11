package registry_usecase

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

type registryStub struct {
	registryStore
	modules   []sqlc.ListRegistryModulesRow
	domains   []sqlc.ListRegistryDomainsRow
	candidate sqlc.GetModuleAdminCandidateRow
	missing   bool
}

func (s *registryStub) ListRegistryModules(
	context.Context, sql.NullString,
) ([]sqlc.ListRegistryModulesRow, error) {
	return s.modules, nil
}

func (s *registryStub) ListRegistryDomains(
	_ context.Context, code sql.NullString,
) ([]sqlc.ListRegistryDomainsRow, error) {
	if !code.Valid {
		return s.domains, nil
	}
	var rows []sqlc.ListRegistryDomainsRow
	for _, row := range s.domains {
		if row.Code == code.String {
			rows = append(rows, row)
		}
	}
	return rows, nil
}

func (s *registryStub) GetModuleAdminCandidate(
	context.Context, int32,
) (sqlc.GetModuleAdminCandidateRow, error) {
	if s.missing {
		return s.candidate, sql.ErrNoRows
	}
	return s.candidate, nil
}

func assertFieldError(t *testing.T, err error, field string) {
	t.Helper()
	var fe *FieldError
	if !errors.As(err, &fe) || fe.Field != field {
		t.Fatalf("seharusnya galat field %q, didapat %v", field, err)
	}
}

func TestCheckAdmin(t *testing.T) {
	id := int32(5)
	active := sqlc.GetModuleAdminCandidateRow{IsActive: true}
	owner := active
	owner.ModuleCode = sql.NullString{String: "sales-management", Valid: true}
	super := active
	super.IsSuperAdmin = true
	tests := []struct {
		name   string
		stub   registryStub
		module string
		valid  bool
	}{
		{"akun bebas", registryStub{candidate: active}, "sales-management", true},
		{"admin modul ini", registryStub{candidate: owner}, "sales-management", true},
		{"admin modul lain", registryStub{candidate: owner}, "partner-management", false},
		{"akun tidak ada", registryStub{missing: true}, "sales-management", false},
		{"nonaktif", registryStub{}, "sales-management", false},
		{"super admin", registryStub{candidate: super}, "sales-management", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := New(&tt.stub).checkAdmin(context.Background(), &id, tt.module)
			if tt.valid && err != nil {
				t.Fatal(err)
			}
			if !tt.valid {
				assertFieldError(t, err, "admin_user_id")
			}
		})
	}
}

func TestCreateDomainMenolakModulLain(t *testing.T) {
	own := "partner-management"
	for _, actor := range []Actor{{Module: &own}, {}} {
		_, err := New(&registryStub{}).CreateDomain(context.Background(), actor,
			DomainInput{Module: "sales-management", Code: "logistics", Name: "Logistik"})
		var ownership *OwnershipError
		if !errors.As(err, &ownership) {
			t.Fatalf("seharusnya OwnershipError, didapat %v", err)
		}
	}
}

func TestCreateDomainMenolakModulDanKodeTidakValid(t *testing.T) {
	admin := Actor{IsSuperAdmin: true}
	_, err := New(&registryStub{}).CreateDomain(context.Background(), admin,
		DomainInput{Module: "tidak-ada", Code: "logistics", Name: "Logistik"})
	assertFieldError(t, err, "module")

	stub := &registryStub{
		modules: []sqlc.ListRegistryModulesRow{{Code: "sales-management"}},
		domains: []sqlc.ListRegistryDomainsRow{{Code: "billing", ModuleCode: "sales-management"}},
	}
	for _, code := range []string{"auth", "billing"} {
		_, err = New(stub).CreateDomain(context.Background(), admin,
			DomainInput{Module: "sales-management", Code: code, Name: "X"})
		assertFieldError(t, err, "code")
	}
}

func TestCreateDomainMenolakDomainKeduaDalamSatuModul(t *testing.T) {
	stub := &registryStub{
		modules: []sqlc.ListRegistryModulesRow{{Code: "sales-management"}},
		domains: []sqlc.ListRegistryDomainsRow{{Code: "billing", ModuleCode: "sales-management"}},
	}
	_, err := New(stub).CreateDomain(context.Background(), Actor{IsSuperAdmin: true},
		DomainInput{Module: "sales-management", Code: "logistics", Name: "Logistik"})
	assertFieldError(t, err, "module")
}

func TestSetDomainStatusMenolakStatusLain(t *testing.T) {
	err := New(&registryStub{}).SetDomainStatus(context.Background(), Actor{}, "billing", "deleted")
	assertFieldError(t, err, "status")
}

func TestBuildActionsMenggabungkanStandarDanKustom(t *testing.T) {
	got := buildActions(
		[]sqlc.ListCustomActionsRow{{Code: "dispatch", ModuleCode: "logistics", Status: sqlc.ReviewStatusPending}},
		map[string]int{"view": 3},
	)
	if len(got) != len(StandardActions)+1 || !got[0].IsStandard || got[0].PermissionCount != 3 {
		t.Fatalf("aksi standar tidak sesuai: %d %+v", len(got), got[0])
	}
	if last := got[len(got)-1]; last.IsStandard || last.Module == nil || last.Status != "pending" {
		t.Fatalf("aksi kustom tidak sesuai: %+v", last)
	}
}
