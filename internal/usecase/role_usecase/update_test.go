package role_usecase

import (
	"context"
	"testing"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

func TestUpdateClearsDescription(t *testing.T) {
	stub := &changeStub{role: sqlc.Role{ID: 5}}
	_, err := New(stub).Update(context.Background(), UpdateInput{ID: 5, SetDescription: true})
	if err != nil {
		t.Fatal(err)
	}
	p := stub.updated
	if !p.SetDescription || p.Description.Valid || p.Name.Valid {
		t.Fatalf("hanya deskripsi yang dikosongkan: %+v", p)
	}
}