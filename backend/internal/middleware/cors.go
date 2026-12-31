package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
)

// CORSMiddleware allows only origins from the comma-separated allowlist.
// A literal "*" entry is honored as "any origin", but — since the response
// always carries Access-Control-Allow-Credentials — a wildcard match never
// sets that header: a browser refuses credentialed requests under a
// wildcard anyway, and sending the header regardless would be a false
// promise to any other client that cookies/Authorization are allowed from
// anywhere. A plain, listed origin keeps getting the existing
// echoed-origin + credentials behavior.
func CORSMiddleware(origins string) gin.HandlerFunc {
	allowedOrigins := make([]string, 0)
	for _, o := range strings.Split(origins, ",") {
		if trimmed := strings.TrimSpace(o); trimmed != "" {
			allowedOrigins = append(allowedOrigins, trimmed)
		}
	}

	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		exactMatch := false
		wildcardMatch := false
		for _, allowed := range allowedOrigins {
			if allowed == "*" {
				wildcardMatch = true
				continue
			}
			if allowed == origin && origin != "" {
				exactMatch = true
				break
			}
		}

		switch {
		case exactMatch:
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
		case wildcardMatch:
			c.Header("Access-Control-Allow-Origin", "*")
		}

		if exactMatch || wildcardMatch {
			c.Header("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
			c.Header("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")
		}

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
