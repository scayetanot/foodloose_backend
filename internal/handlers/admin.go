package handlers

import (
	"net/http"
	"strconv"

	"github.com/foodloose/backend/internal/models"
	"github.com/foodloose/backend/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type AdminHandler struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewAdminHandler(db *gorm.DB, redisClient *redis.Client) *AdminHandler {
	return &AdminHandler{
		db:    db,
		redis: redisClient,
	}
}

// UpdateReportRequest represents the request to update a report
type UpdateReportRequest struct {
	Status string `json:"status" binding:"required" example:"reviewed"`
}

// ModeratePostRequest represents the request to moderate a post
type ModeratePostRequest struct {
	Status string `json:"status" binding:"required" example:"hidden"`
}

// GetReports godoc
// @Summary Get all reports (Admin)
// @Description Get all content reports for moderation
// @Tags admin
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Param status query string false "Filter by status"
// @Success 200 {object} map[string]interface{}
// @Router /admin/reports [get]
func (h *AdminHandler) GetReports(c *gin.Context) {
	page, _ := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 64)
	pageSize, _ := strconv.ParseInt(c.DefaultQuery("page_size", "20"), 10, 64)
	status := c.Query("status")
	offset := (page - 1) * pageSize

	var reports []models.Report
	var total int64

	query := h.db.Model(&models.Report{})

	if status != "" {
		query = query.Where("status = ?", status)
	}

	query.Count(&total)
	query.Preload("Reporter").
		Order("created_at DESC").
		Limit(int(pageSize)).
		Offset(int(offset)).
		Find(&reports)

	c.JSON(http.StatusOK, utils.PaginatedResponse(reports, page, pageSize, total))
}

// UpdateReport godoc
// @Summary Update report status (Admin)
// @Description Update the status of a report
// @Tags admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Report ID"
// @Param request body UpdateReportRequest true "Update report request"
// @Success 200 {object} models.Report
// @Failure 400 {object} utils.ErrorResponseBody
// @Router /admin/reports/{id} [patch]
func (h *AdminHandler) UpdateReport(c *gin.Context) {
	reportID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_ID", "Invalid report ID", nil))
		return
	}

	var req UpdateReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_REQUEST", "Invalid request body", nil))
		return
	}

	// Validate status
	if req.Status != "pending" && req.Status != "reviewed" && req.Status != "resolved" {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_STATUS", "Invalid status", nil))
		return
	}

	var report models.Report
	if err := h.db.Where("id = ?", reportID).First(&report).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, utils.ErrorResponse("REPORT_NOT_FOUND", "Report not found", nil))
		} else {
			c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to fetch report", nil))
		}
		return
	}

	if err := h.db.Model(&report).Update("status", req.Status).Error; err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to update report", nil))
		return
	}

	h.db.Preload("Reporter").First(&report, report.ID)

	c.JSON(http.StatusOK, report)
}

// ModeratePost godoc
// @Summary Moderate a post (Admin)
// @Description Change the status of a post for moderation
// @Tags admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Post ID"
// @Param request body ModeratePostRequest true "Moderate post request"
// @Success 200 {object} models.Post
// @Failure 400 {object} utils.ErrorResponseBody
// @Router /admin/posts/{id} [patch]
func (h *AdminHandler) ModeratePost(c *gin.Context) {
	postID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_ID", "Invalid post ID", nil))
		return
	}

	var req ModeratePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_REQUEST", "Invalid request body", nil))
		return
	}

	// Validate status
	if req.Status != "active" && req.Status != "hidden" && req.Status != "deleted" {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_STATUS", "Invalid status", nil))
		return
	}

	var post models.Post
	if err := h.db.Where("id = ?", postID).First(&post).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, utils.ErrorResponse("POST_NOT_FOUND", "Post not found", nil))
		} else {
			c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to fetch post", nil))
		}
		return
	}

	if err := h.db.Model(&post).Update("status", req.Status).Error; err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to update post", nil))
		return
	}

	h.db.Preload("Author").Preload("Recipe").First(&post, post.ID)

	c.JSON(http.StatusOK, post)
}

