package handlers

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/foodloose/backend/internal/middleware"
	"github.com/foodloose/backend/internal/storage"
	"github.com/foodloose/backend/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MediaHandler struct {
	db          *gorm.DB
	redisClient interface{}
}

func NewMediaHandler(db *gorm.DB, redisClient interface{}) *MediaHandler {
	return &MediaHandler{
		db:          db,
		redisClient: redisClient,
	}
}

// PresignUploadRequest represents the request for presigned upload URL
type PresignUploadRequest struct {
	FileName    string `json:"file_name" binding:"required" example:"photo.jpg"`
	ContentType string `json:"content_type" binding:"required" example:"image/jpeg"`
	FileSize    int64  `json:"file_size" binding:"required" example:"1048576"`
}

// PresignUploadResponse represents the response for presigned upload URL
type PresignUploadResponse struct {
	UploadURL string `json:"upload_url" example:"https://s3.amazonaws.com/bucket/path?signature=..."`
	FileURL   string `json:"file_url" example:"https://s3.amazonaws.com/bucket/path"`
	Key       string `json:"key" example:"uploads/2024/01/uuid-photo.jpg"`
	ExpiresAt string `json:"expires_at" example:"2024-01-01T12:15:00Z"`
}

// GetPresignedUploadURL godoc
// @Summary Get presigned URL for file upload
// @Description Generate a presigned URL for uploading media files to S3
// @Tags media
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body PresignUploadRequest true "Presign upload request"
// @Success 200 {object} PresignUploadResponse
// @Failure 400 {object} utils.ErrorResponseBody
// @Failure 413 {object} utils.ErrorResponseBody
// @Router /media/presign [post]
func (h *MediaHandler) GetPresignedUploadURL(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	var req PresignUploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_REQUEST", "Invalid request body", nil))
		return
	}

	// Validate file size (max 50MB)
	maxSize := int64(50 * 1024 * 1024) // 50MB
	if req.FileSize > maxSize {
		c.JSON(http.StatusRequestEntityTooLarge, utils.ErrorResponse("FILE_TOO_LARGE", fmt.Sprintf("File size exceeds maximum of %d bytes", maxSize), nil))
		return
	}

	// Validate content type
	allowedTypes := map[string]bool{
		"image/jpeg":      true,
		"image/jpg":       true,
		"image/png":       true,
		"image/gif":       true,
		"image/webp":      true,
		"video/mp4":       true,
		"video/quicktime": true,
		"video/x-msvideo": true,
		"video/webm":      true,
	}

	if !allowedTypes[req.ContentType] {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_CONTENT_TYPE", "Content type not allowed", map[string]interface{}{
			"allowed_types": []string{"image/jpeg", "image/png", "image/gif", "image/webp", "video/mp4", "video/quicktime", "video/webm"},
		}))
		return
	}

	// Generate unique key for the file
	ext := filepath.Ext(req.FileName)
	if ext == "" {
		// Try to get extension from content type
		ext = getExtensionFromContentType(req.ContentType)
	}

	// Create key with user ID and timestamp for organization
	now := time.Now()
	key := fmt.Sprintf("uploads/%d/%d/%02d/%s%s",
		currentUser.ID,
		now.Year(),
		now.Month(),
		uuid.New().String(),
		ext,
	)

	// Get storage instance
	storageInstance := storage.GetGlobalStorage()
	if storageInstance == nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("STORAGE_ERROR", "Storage not initialized", nil))
		return
	}

	// Generate presigned URL (valid for 15 minutes)
	expirationMinutes := 15
	uploadURL, fileURL, err := storageInstance.GeneratePresignedUploadURL(context.Background(), key, req.ContentType, expirationMinutes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("STORAGE_ERROR", "Failed to generate upload URL", nil))
		return
	}

	expiresAt := time.Now().Add(time.Duration(expirationMinutes) * time.Minute)

	response := PresignUploadResponse{
		UploadURL: uploadURL,
		FileURL:   fileURL,
		Key:       key,
		ExpiresAt: expiresAt.Format(time.RFC3339),
	}

	c.JSON(http.StatusOK, response)
}

// UploadFile handles direct file uploads for local storage
// @Summary Upload file (local storage only)
// @Description Upload a file directly to local storage using a token
// @Tags media
// @Accept multipart/form-data
// @Produce json
// @Param token query string true "Upload token"
// @Param file formData file true "File to upload"
// @Success 200 {object} map[string]string
// @Failure 400 {object} utils.ErrorResponseBody
// @Router /uploads/upload [post]
func (h *MediaHandler) UploadFile(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("MISSING_TOKEN", "Upload token is required", nil))
		return
	}

	// Get storage instance
	storageInstance := storage.GetGlobalStorage()
	if storageInstance == nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("STORAGE_ERROR", "Storage not initialized", nil))
		return
	}

	// Check if it's local storage
	localStorage, ok := storageInstance.(*storage.LocalStorage)
	if !ok {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_STORAGE", "This endpoint is only for local storage", nil))
		return
	}

	// Validate token
	key, err := localStorage.ValidateToken(token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("INVALID_TOKEN", err.Error(), nil))
		return
	}

	// Get uploaded file
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("MISSING_FILE", "File is required", nil))
		return
	}

	// Open file
	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("FILE_ERROR", "Failed to open file", nil))
		return
	}
	defer src.Close()

	// Read file data
	data, err := io.ReadAll(src)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("FILE_ERROR", "Failed to read file", nil))
		return
	}

	// Save file
	if err := localStorage.SaveFile(key, data); err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("STORAGE_ERROR", "Failed to save file", nil))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "File uploaded successfully",
		"url":     localStorage.GetPublicURL(key),
	})
}

// getExtensionFromContentType returns file extension based on content type
func getExtensionFromContentType(contentType string) string {
	extensions := map[string]string{
		"image/jpeg":      ".jpg",
		"image/jpg":       ".jpg",
		"image/png":       ".png",
		"image/gif":       ".gif",
		"image/webp":      ".webp",
		"video/mp4":       ".mp4",
		"video/quicktime": ".mov",
		"video/x-msvideo": ".avi",
		"video/webm":      ".webm",
	}

	if ext, ok := extensions[contentType]; ok {
		return ext
	}

	// Try to extract from content type (e.g., "image/jpeg" -> ".jpeg")
	parts := strings.Split(contentType, "/")
	if len(parts) == 2 {
		return "." + parts[1]
	}

	return ""
}
