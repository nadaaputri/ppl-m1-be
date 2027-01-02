package audit_usecase

import "testing"

func TestListParamsEscapesSearchAndKeepsPartnerScope(t *testing.T) {
	partnerID := int32(3)
	p := listParams(ListInput{
		PartnerID: &partnerID, Page: 2, PerPage: 10,
		Filter: Filter{Search: "rani_%"},
	})
	if p.IncludeAll || p.PartnerID.Int32 != 3 || p.PageOffset != 10 {
		t.Fatalf("cakupan tidak sesuai: %+v", p)
	}
	if p.Search.String != `rani\_\%` || p.Action.Valid || p.DateFrom.Valid {
		t.Fatalf("filter tidak sesuai: %+v", p)
	}
	if count := countParams(p); count.Search != p.Search || count.IncludeAll {
		t.Fatalf("total harus memakai filter yang sama: %+v", count)
	}
}