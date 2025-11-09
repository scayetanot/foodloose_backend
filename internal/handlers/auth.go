package handlers

import (
	"net/http"
	"strings"

	"github.com/foodloose/backend/internal/firebase"
	"github.com/foodloose/backend/internal/models"
	"github.com/foodloose/backend/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type AuthHandler struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewAuthHandler(db *gorm.DB, redisClient *redis.Client) *AuthHandler {
	return &AuthHandler{
		db:    db,
		redis: redisClient,
	}
}

// FirebaseAuthRequest represents the request body for Firebase authentication
type FirebaseAuthRequest struct {
	IDToken string `json:"idToken" binding:"required" example:"eyJhbGciOiJSUzI1NiIsImtpZCI6..."`
}

// AuthResponse represents the authentication response
type AuthResponse struct {
	Token string       `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	User  *models.User `json:"user"`
}

// FirebaseAuth godoc
// @Summary Authenticate with Firebase
// @Description Verify Firebase ID token and return JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body FirebaseAuthRequest true "Firebase ID Token"
// @Success 200 {object} AuthResponse
// @Failure 400 {object} utils.ErrorResponseBody
// @Failure 401 {object} utils.ErrorResponseBody
// @Failure 500 {object} utils.ErrorResponseBody
// @Router /auth/firebase [post]
func (h *AuthHandler) FirebaseAuth(c *gin.Context) {
	var req FirebaseAuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_REQUEST", "Invalid request body", nil))
		return
	}

	// Verify Firebase ID token
	token, err := firebase.VerifyIDToken(c.Request.Context(), req.IDToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("INVALID_TOKEN", "Failed to verify Firebase token", nil))
		return
	}

	// Extract user information from token
	firebaseUID := token.UID
	email := token.Claims["email"].(string)
	name := ""
	if nameVal, ok := token.Claims["name"].(string); ok {
		name = nameVal
	}

	// Check if user exists
	var user models.User
	result := h.db.Where("firebase_uid = ?", firebaseUID).First(&user)

	if result.Error == gorm.ErrRecordNotFound {
		// Create new user
		handle := generateHandle(email)
		
		// Ensure handle is unique
		originalHandle := handle
		counter := 1
		for {
			var existingUser models.User
			if err := h.db.Where("handle = ?", handle).First(&existingUser).Error; err == gorm.ErrRecordNotFound {
				break
			}
			handle = originalHandle + string(rune(counter))
			counter++
		}

		user = models.User{
			FirebaseUID: firebaseUID,
			Handle:      handle,
			Name:        name,
			Email:       email,
			IsAdmin:     false,
		}

		if err := h.db.Create(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to create user", nil))
			return
		}
	} else if result.Error != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to fetch user", nil))
		return
	}

	// Generate JWT token
	jwtToken, err := utils.GenerateJWT(user.ID, user.FirebaseUID, user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("TOKEN_GENERATION_ERROR", "Failed to generate token", nil))
		return
	}

	c.JSON(http.StatusOK, AuthResponse{
		Token: jwtToken,
		User:  &user,
	})
}

// generateHandle creates a handle from email
func generateHandle(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) > 0 {
		handle := strings.ToLower(parts[0])
		// Remove special characters
		handle = strings.ReplaceAll(handle, ".", "")
		handle = strings.ReplaceAll(handle, "_", "")
		handle = strings.ReplaceAll(handle, "-", "")
		return handle
	}
	return "user"
}

