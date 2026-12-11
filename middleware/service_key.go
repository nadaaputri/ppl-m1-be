package middleware

import (
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/pkg/httpserver"
)

// ServiceKeyHeader dikirim server modul lain, bukan browser.
const ServiceKeyHeader = "X-Service-Key"

// RequireServiceKey menerima permintaan hanya dari server yang memegang kunci.
// Kunci kosong berarti integrasi belum dikonfigurasi, jadi semua permintaan ditolak.
func RequireServiceKey(key string) gin.HandlerFunc {
	expected := []byte(key)
	return func(c *gin.Context) {
		if len(expected) == 0 {
			httpserver.Fail(c, http.StatusServiceUnavailable, httpserver.CodeIntegrationDisabled,
				"Integrasi belum dikonfigurasi")
			c.Abort()
			return
		}
		// ConstantTimeCompare mencegah kunci ditebak dari lama waktu respons.
		given := []byte(c.GetHeader(ServiceKeyHeader))
		if subtle.ConstantTimeCompare(given, expected) != 1 {
			httpserver.Fail(c, http.StatusUnauthorized, httpserver.CodeServiceKeyInvalid,
				"Kunci layanan tidak valid")
			c.Abort()
			return
		}
		c.Next()
	}
}
