package middleware

import (
	"net/http"
	"strings"

	"gitHub.com/Aldriczz/AY.com-backend/services/auth-service/internal/handlers"
	"github.com/gin-gonic/gin"
)

func AuthMiddleware(authHandler *handlers.AuthHandler) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			c.Abort()
			return
		}
		
		splitToken := strings.Split(authHeader, "Bearer ")
		if len(splitToken) != 2 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token format"})
			c.Abort()
			return
		}
		
		tokenString := splitToken[1]
		
		claims, err := authHandler.ValidateToken(c.Request.Context(), tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}
		
		c.Set("userId", claims.UserID)
		c.Set("email", claims.Email)
		c.Set("name", claims.Name)
		c.Set("username", claims.Username)
		c.Set("profilePictureUrl", claims.ProfilePictureURL)
		c.Set("bannerUrl", claims.BannerURL)
		c.Set("isAdmin", claims.IsAdmin)
		
		c.Next()
	}
}

func RoleMiddleware(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized - no role found"})
			c.Abort()
			return
		}
		
		roleStr, ok := userRole.(string)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error - role type assertion failed"})
			c.Abort()
			return
		}
		
		allowed := false
		for _, role := range roles {
			if role == roleStr {
				allowed = true
				break
			}
		}
		
		if !allowed {
			c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden - insufficient permissions"})
			c.Abort()
			return
		}
		
		c.Next()
	}
}