package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/foodloose/backend/internal/models"
	"github.com/foodloose/backend/internal/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// AuthRequired is middleware that requires a valid JWT token
func AuthRequired(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "Authorization header required", nil))
			c.Abort()
			return
		}

		// Extract token from "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "Invalid authorization header format", nil))
			c.Abort()
			return
		}

		token := parts[1]

		// Verify JWT token
		claims, err := utils.VerifyJWT(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "Invalid or expired token", nil))
			c.Abort()
			return
		}

		// Get user from database
		var user models.User
		if err := db.Where("id = ?", claims.UserID).First(&user).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not found", nil))
			} else {
				c.JSON(http.StatusInternalServerError, utils.ErrorResponse("INTERNAL_ERROR", "Failed to fetch user", nil))
			}
			c.Abort()
			return
		}

		// Check if user is deleted
		if user.DeletedAt != nil {
			c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User account is deleted", nil))
			c.Abort()
			return
		}

		// Set user in context
		c.Set("user", &user)
		c.Set("user_id", user.ID)

		c.Next()
	}
}

// AdminRequired is middleware that requires admin privileges
func AdminRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		userInterface, exists := c.Get("user")
		if !exists {
			c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
			c.Abort()
			return
		}

		user, ok := userInterface.(*models.User)
		if !ok {
			c.JSON(http.StatusInternalServerError, utils.ErrorResponse("INTERNAL_ERROR", "Invalid user context", nil))
			c.Abort()
			return
		}

		if !user.IsAdmin {
			c.JSON(http.StatusForbidden, utils.ErrorResponse("FORBIDDEN", "Admin privileges required", nil))
			c.Abort()
			return
		}

		c.Next()
	}
}

// GetCurrentUser retrieves the current user from context
func GetCurrentUser(c *gin.Context) (*models.User, error) {
	userInterface, exists := c.Get("user")
	if !exists {
		return nil, nil
	}

	user, ok := userInterface.(*models.User)
	if !ok {
		return nil, nil
	}

	return user, nil
}

// RateLimiter is middleware for rate limiting
func RateLimiter(requestsPerMinute int) gin.HandlerFunc {
	type client struct {
		count     int
		resetTime time.Time
	}

	clients := make(map[string]*client)

	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		if cl, exists := clients[ip]; exists {
			if now.After(cl.resetTime) {
				cl.count = 1
				cl.resetTime = now.Add(time.Minute)
			} else {
				cl.count++
				if cl.count > requestsPerMinute {
					c.JSON(http.StatusTooManyRequests, utils.ErrorResponse("RATE_LIMIT_EXCEEDED", "Too many requests", nil))
					c.Abort()
					return
				}
			}
		} else {
			clients[ip] = &client{
				count:     1,
				resetTime: now.Add(time.Minute),
			}
		}

		c.Next()
	}
}

