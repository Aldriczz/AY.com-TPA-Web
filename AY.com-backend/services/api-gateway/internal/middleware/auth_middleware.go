package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	pb_auth "gitHub.com/Aldriczz/AY.com-backend/common/proto/auth"
	"github.com/gin-gonic/gin"
)

type AuthMiddleware struct {
	authClient pb_auth.AuthServiceClient
}

func NewAuthMiddleware(authClient pb_auth.AuthServiceClient) *AuthMiddleware {
	return &AuthMiddleware{authClient}
}

func (m *AuthMiddleware) Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header format must be Bearer {token}"})
			c.Abort()
			return
		}

		token := parts[1]

		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		resp, err := m.authClient.ValidateToken(ctx, &pb_auth.ValidateTokenRequest{Token: token})
		if err != nil || !resp.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		c.Set("userId", resp.UserId)
		c.Set("email", resp.Email)
		c.Set("name", resp.Name)
		c.Set("isAdmin", resp.IsAdmin)

		c.Next()
	}
}