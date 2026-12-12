package middleware

import (
	"crypto/sha256"
	"crypto/subtle"

	"github.com/gin-gonic/gin"
)

const (
	ServiceKeyHeader = "X-Service-Key"
	CallerM3         = "m3"
	serviceCallerKey = "service_caller"
)

func ServiceKey(caller, key string) gin.HandlerFunc {
	return func(c *gin.Context) {
		given := c.GetHeader(ServiceKeyHeader)
		if given == "" {
			return
		}
		if key == "" || !sameKey(given, key) {
			unauthenticated(c)
			return
		}
		c.Set(serviceCallerKey, caller)
	}
}

func sameKey(given, key string) bool {
	a, b := sha256.Sum256([]byte(given)), sha256.Sum256([]byte(key))
	return subtle.ConstantTimeCompare(a[:], b[:]) == 1
}

func ServiceCaller(c *gin.Context) string {
	caller, _ := c.Get(serviceCallerKey)
	name, _ := caller.(string)
	return name
}

func UnlessService(next gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		if ServiceCaller(c) != "" {
			return
		}
		next(c)
	}
}