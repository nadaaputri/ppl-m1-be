package registry_usecase

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

type actionStub struct {
	registryStub
	actions  []sqlc.ListCustomActionsRow
	reviewed sqlc.ReviewRegistryActionParams
	missing  bool
}

func (s *actionStub) ListCustomActions(context.Context) ([]sqlc.ListCustomActionsRow, error) {
	return s.actions, nil
}

func (s *actionStub) ReviewRegistryAction(
	_ context.Context, p sqlc.ReviewRegistryActionParams,
) (string, error) {
	s.reviewed = p
	if s.missing {
		return "", sql.ErrNoRows
	}
	return p.Code, nil
}

func TestProposeActionMenolakKodeTidakValid(t *testing.T) {
	stub := &actionStub{
		registryStub: registryStub{modules: []sqlc.ListRegistryModulesRow{{Code: "logistics-management"}}},
		actions: []sqlc.ListCustomActionsRow{
			{Code: "scan", Status: sqlc.ReviewStatusPending},
			{Code: "blacklist", Status: sqlc.ReviewStatusRejected},
		},
	}
	for _, code := range []string{"remove", "view", "scan", "blacklist", "Dispatch"} {
		t.Run(code, func(t *testing.T) {
			_, err := New(stub).ProposeAction(context.Background(), Actor{IsSuperAdmin: true},
				ActionInput{Module: "logistics-management", Code: code, Description: "Arti"})
			assertFieldError(t, err, "code")
		})
	}
}

func TestReviewAction(t *testing.T) {
	stub := &actionStub{}
	if err := New(stub).ReviewAction(context.Background(), Actor{}, "scan", true); err != nil {
		t.Fatal(err)
	}
	if stub.reviewed.Status != sqlc.ReviewStatusApproved {
		t.Fatalf("status %s, diharapkan approved", stub.reviewed.Status)
	}

	stub = &actionStub{missing: true, actions: []sqlc.ListCustomActionsRow{{Code: "scan"}}}
	err := New(stub).ReviewAction(context.Background(), Actor{}, "scan", false)
	if !errors.Is(err, ErrActionReviewed) {
		t.Fatalf("seharusnya ErrActionReviewed, didapat %v", err)
	}
	err = New(stub).ReviewAction(context.Background(), Actor{}, "tidak-ada", false)
	if !errors.Is(err, ErrActionNotFound) {
		t.Fatalf("seharusnya ErrActionNotFound, didapat %v", err)
	}
}
