package role_route

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestOptionalTextSeparatesNullFromOmitted(t *testing.T) {
	var req updateRequest
	if err := json.Unmarshal([]byte(`{"description":null}`), &req); err != nil {
		t.Fatal(err)
	}
	if req.Name.Set || !req.Description.Set || req.Description.Value != nil {
		t.Fatalf("hasil tidak sesuai: %+v", req)
	}
}

func TestUpdateFieldErrors(t *testing.T) {
	long := `{"name":"` + strings.Repeat("a", 101) + `"}`
	cases := map[string]int{`{}`: 0, `{"name":"Kasir"}`: 0, `{"name":" "}`: 1, `{"name":null}`: 1, long: 1}
	for body, want := range cases {
		var req updateRequest
		if err := json.Unmarshal([]byte(body), &req); err != nil {
			t.Fatal(err)
		}
		if got := len(updateFieldErrors(req)); got != want {
			t.Errorf("%s: %d galat, diharapkan %d", body, got, want)
		}
	}
}