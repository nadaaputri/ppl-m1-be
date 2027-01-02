package audit_route

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/audit_usecase"
	"ppl-m1-be/internal/usecase/utils"
	"ppl-m1-be/pkg/httpserver"
)

func parseFilter(c *gin.Context) (audit_usecase.Filter, bool) {
	from, ok := queryDate(c, "date_from")
	if !ok {
		return audit_usecase.Filter{}, false
	}
	to, ok := queryDate(c, "date_to")
	if !ok {
		return audit_usecase.Filter{}, false
	}
	if to != nil {
		next := to.AddDate(0, 0, 1)
		to = &next
	}
	return audit_usecase.Filter{
		Search: strings.TrimSpace(c.Query("q")), Action: c.Query("action"),
		Resource: c.Query("resource"), From: from, Before: to,
	}, true
}

func queryDate(c *gin.Context, key string) (*time.Time, bool) {
	raw := c.Query(key)
	if raw == "" {
		return nil, true
	}
	day, err := time.ParseInLocation(time.DateOnly, raw, utils.WIB)
	if err != nil {
		httpserver.Fail(c, http.StatusBadRequest, httpserver.CodeInvalidParameter, "Parameter tidak valid")
		return nil, false
	}
	return &day, true
}