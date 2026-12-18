package registry_usecase

import "testing"

func TestDomainCodeError(t *testing.T) {
	cases := map[string]bool{
		"partner": true, "m3": false, "finance": false,
		"finance-service": false, "Partner": false, "-partner": false,
	}
	for code, valid := range cases {
		if got := domainCodeError(code) == nil; got != valid {
			t.Errorf("%q: valid=%v, diharapkan %v", code, got, valid)
		}
	}
}