package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// CORS allows the configured frontend origin(s) to call the API with credentials.
// frontendOrigin may be a comma-separated list (e.g. dev + docker ports).
func CORS(frontendOrigin string) gin.HandlerFunc {
	// Allow-list is driven entirely by ALLOWED_ORIGINS (see config.Load). No origin
	// is hardcoded, so production can be locked to exactly one origin.
	allowedOrigins := map[string]bool{}
	for _, o := range strings.Split(frontendOrigin, ",") {
		if o = strings.TrimSpace(o); o != "" {
			allowedOrigins[o] = true
		}
	}

	return func(c *gin.Context) {
		// The allowed origin is chosen per-request, so caches/proxies must key on Origin.
		c.Header("Vary", "Origin")

		origin := c.Request.Header.Get("Origin")
		if allowedOrigins[origin] {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			c.Header("Access-Control-Max-Age", "600")
		}

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
