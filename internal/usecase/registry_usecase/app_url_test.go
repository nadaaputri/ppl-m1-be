package registry_usecase

import "testing"

func TestNormalizeAppURL(t *testing.T) {
	ptr := func(s string) *string { return &s }
	cases := []struct {
		name  string
		in    *string
		want  string
		valid bool
		fails bool
	}{
		{name: "nil berarti kosong", in: nil},
		{name: "spasi berarti kosong", in: ptr("   ")},
		{name: "https dengan garis miring akhir", in: ptr("https://m3.araya.id/"), want: "https://m3.araya.id", valid: true},
		{name: "https dengan path dasar", in: ptr("https://hub.araya.id/m3"), want: "https://hub.araya.id/m3", valid: true},
		{name: "http localhost", in: ptr("http://localhost:5174"), want: "http://localhost:5174", valid: true},
		{name: "http bukan localhost", in: ptr("http://m3.araya.id"), fails: true},
		{name: "tanpa skema", in: ptr("m3.araya.id"), fails: true},
		{name: "dengan query", in: ptr("https://m3.araya.id?x=1"), fails: true},
		{name: "dengan kredensial", in: ptr("https://a:b@m3.araya.id"), fails: true},
		{name: "javascript", in: ptr("javascript:alert(1)"), fails: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeAppURL(tc.in)
			if tc.fails {
				if err == nil {
					t.Fatalf("seharusnya gagal, dapat %q", got.String)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.Valid != tc.valid || got.String != tc.want {
				t.Fatalf("dapat %+v, ingin %q", got, tc.want)
			}
		})
	}
}
