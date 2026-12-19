package user_route

import (
	"encoding/json"
	"testing"
)

func decodeUpdate(t *testing.T, body string) updateUserRequest {
	t.Helper()
	var req updateUserRequest
	if err := json.Unmarshal([]byte(body), &req); err != nil {
		t.Fatal(err)
	}
	return req
}

func TestDivisionChangeDistinguishesNullFromOmitted(t *testing.T) {
	cases := map[string]struct {
		body  string
		code  string
		clear bool
	}{
		"dihilangkan": {`{"name":"A"}`, "", false},
		"null":        {`{"division":null}`, "", true},
		"kosong":      {`{"division":"  "}`, "", true},
		"diisi":       {`{"division":"keuangan"}`, "keuangan", false},
	}
	for name, tc := range cases {
		code, clear := decodeUpdate(t, tc.body).divisionChange()
		got := ""
		if code != nil {
			got = *code
		}
		if got != tc.code || clear != tc.clear {
			t.Errorf("%s: didapat (%q, %v)", name, got, clear)
		}
	}
}

func TestUpdateFieldErrorsAcceptsNullDivisionOnly(t *testing.T) {
	if f := updateFieldErrors(decodeUpdate(t, `{"division":null}`)); len(f) != 0 {
		t.Fatalf("null seharusnya valid, didapat %v", f)
	}
	if f := updateFieldErrors(decodeUpdate(t, `{}`)); f["body"] == "" {
		t.Fatal("body kosong seharusnya ditolak")
	}
}