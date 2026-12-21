package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RegistrationGate blocks POST /auth/register with 403 when registration is
// closed (REGISTRATION_OPEN=false). It changes nothing else: login, refresh
// and every protected route are untouched. This is the switch operators
// flip off once the production team accounts exist, so the board stops
// accepting new signups from anyone who finds the URL.
func RegistrationGate(open bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !open {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "O cadastro está fechado no momento. Peça a um administrador para criar sua conta.",
			})
			return
		}
		c.Next()
	}
}
