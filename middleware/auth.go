package middleware

import (
	"fmt"
	"go-resume/config"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			fmt.Println("AuthMiddleware: Missing or malformed Authorization header")
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			return
		}

		tokenString := strings.Replace(authHeader, "Bearer ", "", 1)

		// Verify token using Supabase API
		// This handles different signing methods (HS256, ES256) automatically
		// and ensures the token is valid and not revoked.
		user, err := config.Client.Auth.User(c.Request.Context(), tokenString)
		if err != nil {
			fmt.Printf("AuthMiddleware: Token verification failed: %v\n", err)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			return
		}

		if user == nil {
			fmt.Println("AuthMiddleware: User not found")
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
			return
		}

		fmt.Printf("AuthMiddleware: Authenticated user id: %s\n", user.ID)
		c.Set("user_id", user.ID)

		c.Next()
	}
}
