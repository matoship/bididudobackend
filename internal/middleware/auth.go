package middleware

import (
	"net/http"
	"strings"

	"firebase.google.com/go/v4/auth"
	"github.com/gin-gonic/gin"
)

type AuthMiddleware struct {
	auth *auth.Client
}

func NewAuthMiddleware(authClient *auth.Client) *AuthMiddleware {
	return &AuthMiddleware{auth: authClient}
}

func (m *AuthMiddleware) Handle() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
			return
		}
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header"})
			return
		}
		tokenString := parts[1]
		token, err := m.auth.VerifyIDToken(c.Request.Context(), tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		uid := token.UID
		c.Set("uid", uid)
		c.Next()
	}
}

func RequireMatchingUID() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenUID, _ := c.Get("uid")
		paramUID := c.Param("uid")
		if tokenUID == nil || tokenUID.(string) != paramUID {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "uid mismatch"})
			return
		}
		c.Next()
	}
}
