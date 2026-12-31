package sso_usecase

import (
	"context"
	"errors"
	"testing"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

type storeStub struct {
	rows      []sqlc.ListAccessibleModulesRow
	err       error
	gotUser   int32
	created   []sqlc.CreateHandoffCodeParams
	createErr error
	consumeEmail string
	consumeErr   error
	consumed     []sqlc.ConsumeHandoffCodeParams
}

func (s *storeStub) CreateHandoffCode(_ context.Context, p sqlc.CreateHandoffCodeParams) error {
	s.created = append(s.created, p)
	return s.createErr
}

func (s *storeStub) ListAccessibleModules(_ context.Context, id int32) ([]sqlc.ListAccessibleModulesRow, error) {
	s.gotUser = id
	return s.rows, s.err
}

func (s *storeStub) ConsumeHandoffCode(_ context.Context, p sqlc.ConsumeHandoffCodeParams) (string, error) {
	s.consumed = append(s.consumed, p)
	return s.consumeEmail, s.consumeErr
}

func TestListModulesPassesUserAndRows(t *testing.T) {
	stub := &storeStub{rows: []sqlc.ListAccessibleModulesRow{{Code: "m3", Name: "Partner", AppUrl: "https://m3.araya.id"}}}
	rows, err := New(stub).ListModules(context.Background(), 9)
	if err != nil || len(rows) != 1 || rows[0].Code != "m3" {
		t.Fatalf("hasil tidak sesuai: %v %v", rows, err)
	}
	if stub.gotUser != 9 {
		t.Fatalf("user_id diteruskan %d, mau 9", stub.gotUser)
	}
}

func TestListModulesReturnsStoreError(t *testing.T) {
	boom := errors.New("db mati")
	_, err := New(&storeStub{err: boom}).ListModules(context.Background(), 1)
	if !errors.Is(err, boom) {
		t.Fatalf("error store harus diteruskan, dapat %v", err)
	}
}