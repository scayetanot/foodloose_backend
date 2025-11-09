package handlers

import (
	"net/http"

	"github.com/foodloose/backend/internal/middleware"
	"github.com/foodloose/backend/internal/models"
	"github.com/foodloose/backend/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type ReportHandler struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewReportHandler(db *gorm.DB, redisClient *redis.Client) *ReportHandler {
	return &ReportHandler{
		db:    db,
		redis: redisClient,
	}
}

// CreateReportRequest represents the request to create a report
type CreateReportRequest struct {
	TargetType string  `json:"target_type" binding:"required" example:"post"`
	TargetID   int64   `json:"target_id" binding:"required" example:"123"`
	Reason     string  `json:"reason" binding:"required" example:"spam"`
	Notes      *string `json:"notes"`
}

// CreateReport godoc
// @Summary Create a report
// @Description Report content (post, comment, or user)
// @Tags reports
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateReportRequest true "Create report request"
// @Success 201 {object} models.Report
// @Failure 400 {object} utils.ErrorResponseBody
// @Router /reports [post]
func (h *ReportHandler) CreateReport(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	var req CreateReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_REQUEST", "Invalid request body", nil))
		return
	}

	// Validate target type
	if req.TargetType != "post" && req.TargetType != "comment" && req.TargetType != "user" {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_TYPE", "Invalid target type", nil))
		return
	}

	report := models.Report{
		ReporterID: currentUser.ID,
		TargetType: req.TargetType,
		TargetID:   req.TargetID,
		Reason:     req.Reason,
		Notes:      req.Notes,
		Status:     "pending",
	}

	if err := h.db.Create(&report).Error; err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to create report", nil))
		return
	}

	// Load reporter
	h.db.Preload("Reporter").First(&report, report.ID)

	c.JSON(http.StatusCreated, report)
}

