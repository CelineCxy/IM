package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RequiredRole(requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetInt64("user_id") <= 0 {
			abortUnauthorized(c)
			return
		}
		if c.GetString("role") != requiredRole {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"message": "没有访问权限",
				"data":    nil,
			})
			return
		}
		c.Next()
	}
}
