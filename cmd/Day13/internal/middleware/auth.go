package middleware

import (
	"im/cmd/Day13/internal/auth"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func JWTAuth(secret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Authorization: Bearer <token>
		parts := strings.Fields(c.GetHeader("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			abortUnauthorized(c)
			return
		}
		claims, err := auth.ParseAccessToken(parts[1], secret)
		if err != nil {
			abortUnauthorized(c)
			return
		}
		userID, err := strconv.ParseInt(claims.Subject, 10, 64)
		if err != nil || userID <= 0 {
			abortUnauthorized(c)
			return
		}
		c.Set("user_id", userID)
		c.Set("username", claims.UserName)
		c.Set("role", claims.Role)
		c.Next()
	}
}

func abortUnauthorized(c *gin.Context) {
	c.Header("WWW-Authenticate", "Bearer")
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
		"message": "登录凭证无效或已过期",
		"data":    nil,
	})
}
