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

type NotificationHandler struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewNotificationHandler(db *gorm.DB, redisClient *redis.Client) *NotificationHandler {
	return &NotificationHandler{
		db:    db,
		redis: redisClient,
	}
}

// GetNotifications godoc
// @Summary Get user notifications
// @Description Get notifications for the authenticated user
// @Tags notifications
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Param unread_only query bool false "Show only unread notifications" default(false)
// @Success 200 {object} map[string]interface{}
// @Router /notifications [get]
func (h *NotificationHandler) GetNotifications(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	page, _ := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 64)
	pageSize, _ := strconv.ParseInt(c.DefaultQuery("page_size", "20"), 10, 64)
	unreadOnly := c.DefaultQuery("unread_only", "false") == "true"
	offset := (page - 1) * pageSize

	var notifications []models.Notification
	var total int64

	query := h.db.Model(&models.Notification{}).Where("user_id = ?", currentUser.ID)

	if unreadOnly {
		query = query.Where("is_read = ?", false)
	}

	query.Count(&total)
	query.Preload("Actor").Preload("Post").Preload("Comment").
		Order("created_at DESC").
		Limit(int(pageSize)).
		Offset(int(offset)).
		Find(&notifications)

	c.JSON(http.StatusOK, utils.PaginatedResponse(notifications, page, pageSize, total))
}

// MarkAsRead godoc
// @Summary Mark notification as read
// @Description Mark a notification as read
// @Tags notifications
// @Produce json
// @Security BearerAuth
// @Param id path int true "Notification ID"
// @Success 200 {object} map[string]string
// @Failure 404 {object} utils.ErrorResponseBody
// @Router /notifications/{id}/read [post]
func (h *NotificationHandler) MarkAsRead(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	notificationID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_ID", "Invalid notification ID", nil))
		return
	}

	var notification models.Notification
	if err := h.db.Where("id = ? AND user_id = ?", notificationID, currentUser.ID).First(&notification).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, utils.ErrorResponse("NOTIFICATION_NOT_FOUND", "Notification not found", nil))
		} else {
			c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to fetch notification", nil))
		}
		return
	}

	if err := h.db.Model(&notification).Update("is_read", true).Error; err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to update notification", nil))
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notification marked as read"})
}

