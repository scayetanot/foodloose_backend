package handlers

import (
	"net/http"
	"strconv"

	"github.com/foodloose/backend/internal/middleware"
	"github.com/foodloose/backend/internal/models"
	"github.com/foodloose/backend/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type UserHandler struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewUserHandler(db *gorm.DB, redisClient *redis.Client) *UserHandler {
	return &UserHandler{
		db:    db,
		redis: redisClient,
	}
}

// UpdateUserRequest represents the request to update user profile
type UpdateUserRequest struct {
	Name      *string `json:"name"`
	Handle    *string `json:"handle"`
	Bio       *string `json:"bio"`
	AvatarURL *string `json:"avatar_url"`
}

// GetMe godoc
// @Summary Get current user profile
// @Description Get the authenticated user's profile
// @Tags users
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.User
// @Failure 401 {object} utils.ErrorResponseBody
// @Router /users/me [get]
func (h *UserHandler) GetMe(c *gin.Context) {
	user, err := middleware.GetCurrentUser(c)
	if err != nil || user == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	c.JSON(http.StatusOK, user)
}

// UpdateMe godoc
// @Summary Update current user profile
// @Description Update the authenticated user's profile
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body UpdateUserRequest true "Update user request"
// @Success 200 {object} models.User
// @Failure 400 {object} utils.ErrorResponseBody
// @Failure 401 {object} utils.ErrorResponseBody
// @Router /users/me [patch]
func (h *UserHandler) UpdateMe(c *gin.Context) {
	user, err := middleware.GetCurrentUser(c)
	if err != nil || user == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_REQUEST", "Invalid request body", nil))
		return
	}

	// Update fields if provided
	if req.Name != nil {
		user.Name = *req.Name
	}
	if req.Handle != nil {
		// Check if handle is already taken
		var existingUser models.User
		if err := h.db.Where("handle = ? AND id != ?", *req.Handle, user.ID).First(&existingUser).Error; err == nil {
			c.JSON(http.StatusBadRequest, utils.ErrorResponse("HANDLE_TAKEN", "Handle is already taken", nil))
			return
		}
		user.Handle = *req.Handle
	}
	if req.Bio != nil {
		user.Bio = req.Bio
	}
	if req.AvatarURL != nil {
		user.AvatarURL = req.AvatarURL
	}

	if err := h.db.Save(user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to update user", nil))
		return
	}

	c.JSON(http.StatusOK, user)
}

// GetUser godoc
// @Summary Get user by ID
// @Description Get a user's public profile by ID
// @Tags users
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID"
// @Success 200 {object} models.User
// @Failure 404 {object} utils.ErrorResponseBody
// @Router /users/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_ID", "Invalid user ID", nil))
		return
	}

	var user models.User
	if err := h.db.Where("id = ?", userID).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, utils.ErrorResponse("USER_NOT_FOUND", "User not found", nil))
		} else {
			c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to fetch user", nil))
		}
		return
	}

	c.JSON(http.StatusOK, user)
}

// Follow godoc
// @Summary Follow a user
// @Description Follow another user
// @Tags users
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID to follow"
// @Success 200 {object} map[string]string
// @Failure 400 {object} utils.ErrorResponseBody
// @Router /users/{id}/follow [post]
func (h *UserHandler) Follow(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	followeeID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_ID", "Invalid user ID", nil))
		return
	}

	if currentUser.ID == followeeID {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_OPERATION", "Cannot follow yourself", nil))
		return
	}

	// Check if already following
	var existingFollow models.Follow
	if err := h.db.Where("follower_id = ? AND followee_id = ?", currentUser.ID, followeeID).First(&existingFollow).Error; err == nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("ALREADY_FOLLOWING", "Already following this user", nil))
		return
	}

	// Create follow relationship
	follow := models.Follow{
		FollowerID: currentUser.ID,
		FolloweeID: followeeID,
	}

	if err := h.db.Create(&follow).Error; err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to follow user", nil))
		return
	}

	// TODO: Create notification for followee

	c.JSON(http.StatusOK, gin.H{"message": "Successfully followed user"})
}

// Unfollow godoc
// @Summary Unfollow a user
// @Description Unfollow a user
// @Tags users
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID to unfollow"
// @Success 200 {object} map[string]string
// @Failure 400 {object} utils.ErrorResponseBody
// @Router /users/{id}/follow [delete]
func (h *UserHandler) Unfollow(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	followeeID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_ID", "Invalid user ID", nil))
		return
	}

	result := h.db.Where("follower_id = ? AND followee_id = ?", currentUser.ID, followeeID).Delete(&models.Follow{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to unfollow user", nil))
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("NOT_FOLLOWING", "Not following this user", nil))
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Successfully unfollowed user"})
}

// Block godoc
// @Summary Block a user
// @Description Block another user
// @Tags users
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID to block"
// @Success 200 {object} map[string]string
// @Failure 400 {object} utils.ErrorResponseBody
// @Router /users/{id}/block [post]
func (h *UserHandler) Block(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	blockedID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_ID", "Invalid user ID", nil))
		return
	}

	if currentUser.ID == blockedID {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_OPERATION", "Cannot block yourself", nil))
		return
	}

	// Check if already blocked
	var existingBlock models.Block
	if err := h.db.Where("blocker_id = ? AND blocked_id = ?", currentUser.ID, blockedID).First(&existingBlock).Error; err == nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("ALREADY_BLOCKED", "Already blocked this user", nil))
		return
	}

	// Create block relationship
	block := models.Block{
		BlockerID: currentUser.ID,
		BlockedID: blockedID,
	}

	if err := h.db.Create(&block).Error; err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to block user", nil))
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Successfully blocked user"})
}

// Unblock godoc
// @Summary Unblock a user
// @Description Unblock a user
// @Tags users
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID to unblock"
// @Success 200 {object} map[string]string
// @Failure 400 {object} utils.ErrorResponseBody
// @Router /users/{id}/block [delete]
func (h *UserHandler) Unblock(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	blockedID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_ID", "Invalid user ID", nil))
		return
	}

	result := h.db.Where("blocker_id = ? AND blocked_id = ?", currentUser.ID, blockedID).Delete(&models.Block{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to unblock user", nil))
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("NOT_BLOCKED", "Not blocking this user", nil))
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Successfully unblocked user"})
}

