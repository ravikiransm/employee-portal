package middleware

import (
	"net/http"

	"employee-portal/internal/models"

	"github.com/gin-gonic/gin"
)

// RequireRole returns a middleware that allows the request only when the
// authenticated user's role is one of the listed allowed roles.
// JWTAuth must run before this middleware so that ContextKeyRole is populated.
func RequireRole(allowed ...models.Role) gin.HandlerFunc {
	permitted := make(map[models.Role]struct{}, len(allowed))
	for _, r := range allowed {
		permitted[r] = struct{}{}
	}

	return func(c *gin.Context) {
		rawRole, exists := c.Get(ContextKeyRole)
		if !exists {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "no role in token"})
			return
		}

		role := models.Role(rawRole.(string))
		if _, ok := permitted[role]; !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "insufficient role"})
			return
		}

		c.Next()
	}
}
