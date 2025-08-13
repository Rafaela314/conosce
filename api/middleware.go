package api

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware provides basic authentication
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		// Basic token validation (replace with JWT or proper auth)
		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token == "" || token == authHeader {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token format"})
			c.Abort()
			return
		}

		// TODO: Validate token against database or JWT
		// For now, just check if token exists
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		// Set user ID in context (placeholder)
		c.Set("userID", int64(1))
		c.Next()
	}
}

// AdminMiddleware checks if user has admin role
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: Check user role from database
		// For now, allow all authenticated users
		c.Next()
	}
}

// InstructorMiddleware checks if user has instructor role
func InstructorMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: Check user role from database
		// For now, allow all authenticated users
		c.Next()
	}
}
