
package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {

		// Get the user's role from JWT middleware
		userRole := c.GetString("role")

		// Check whether the user's role is allowed
		authorized := false

		for _, role := range allowedRoles {
			if userRole == role {
				authorized = true
				break
			}
		}

		// Reject unauthorized users
		if !authorized {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "You don't have permission to access this resource",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
