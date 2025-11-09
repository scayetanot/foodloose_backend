package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestMediaHandler_GetPresignedUploadURL_Unauthorized(t *testing.T) {
	db := setupTestDB(t)
	router := setupTestRouter()

	handler := NewMediaHandler(db, nil)
	router.POST("/media/presign", handler.GetPresignedUploadURL)

	reqBody := PresignUploadRequest{
		FileName:    "test.jpg",
		ContentType: "image/jpeg",
		FileSize:    1024,
	}
	jsonBody, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/media/presign", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestMediaHandler_GetPresignedUploadURL_InvalidRequest(t *testing.T) {
	db := setupTestDB(t)
	testUser := createTestUser(db, "testuser", "test@example.com")

	handler := NewMediaHandler(db, nil)

	// Create a new router with middleware
	router := gin.New()
	router.Use(func(c *gin.Context) {
		setCurrentUser(c, testUser)
		c.Next()
	})
	router.POST("/media/presign", handler.GetPresignedUploadURL)

	// Test with invalid JSON
	req, _ := http.NewRequest("POST", "/media/presign", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestMediaHandler_GetPresignedUploadURL_FileTooLarge(t *testing.T) {
	db := setupTestDB(t)
	testUser := createTestUser(db, "testuser", "test@example.com")

	handler := NewMediaHandler(db, nil)

	// Create a new router with middleware
	router := gin.New()
	router.Use(func(c *gin.Context) {
		setCurrentUser(c, testUser)
		c.Next()
	})
	router.POST("/media/presign", handler.GetPresignedUploadURL)

	// File size exceeds 50MB
	reqBody := PresignUploadRequest{
		FileName:    "large.jpg",
		ContentType: "image/jpeg",
		FileSize:    51 * 1024 * 1024, // 51MB
	}
	jsonBody, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/media/presign", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusRequestEntityTooLarge, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Contains(t, response, "error")
}

func TestMediaHandler_GetPresignedUploadURL_InvalidContentType(t *testing.T) {
	db := setupTestDB(t)
	testUser := createTestUser(db, "testuser", "test@example.com")

	handler := NewMediaHandler(db, nil)

	// Create a new router with middleware
	router := gin.New()
	router.Use(func(c *gin.Context) {
		setCurrentUser(c, testUser)
		c.Next()
	})
	router.POST("/media/presign", handler.GetPresignedUploadURL)

	// Invalid content type
	reqBody := PresignUploadRequest{
		FileName:    "document.pdf",
		ContentType: "application/pdf",
		FileSize:    1024,
	}
	jsonBody, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/media/presign", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Contains(t, response, "error")
	errorData := response["error"].(map[string]interface{})
	assert.Equal(t, "INVALID_CONTENT_TYPE", errorData["code"])
}

func TestMediaHandler_GetPresignedUploadURL_ValidImageTypes(t *testing.T) {
	validTypes := []string{
		"image/jpeg",
		"image/jpg",
		"image/png",
		"image/gif",
		"image/webp",
	}

	for _, contentType := range validTypes {
		t.Run(contentType, func(t *testing.T) {
			db := setupTestDB(t)
			router := setupTestRouter()

			testUser := createTestUser(db, "testuser", "test@example.com")

			handler := NewMediaHandler(db, nil)

			router.POST("/media/presign", func(c *gin.Context) {
				setCurrentUser(c, testUser)
				handler.GetPresignedUploadURL(c)
			})

			reqBody := PresignUploadRequest{
				FileName:    "test.jpg",
				ContentType: contentType,
				FileSize:    1024,
			}
			jsonBody, _ := json.Marshal(reqBody)

			req, _ := http.NewRequest("POST", "/media/presign", bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			// Should not return 400 for valid content types
			// Note: Will return 500 if S3 is not configured, but that's expected in tests
			assert.NotEqual(t, http.StatusBadRequest, w.Code)
		})
	}
}

func TestMediaHandler_GetPresignedUploadURL_ValidVideoTypes(t *testing.T) {
	validTypes := []string{
		"video/mp4",
		"video/quicktime",
		"video/webm",
	}

	for _, contentType := range validTypes {
		t.Run(contentType, func(t *testing.T) {
			db := setupTestDB(t)
			router := setupTestRouter()

			testUser := createTestUser(db, "testuser", "test@example.com")

			handler := NewMediaHandler(db, nil)

			router.POST("/media/presign", func(c *gin.Context) {
				setCurrentUser(c, testUser)
				handler.GetPresignedUploadURL(c)
			})

			reqBody := PresignUploadRequest{
				FileName:    "test.mp4",
				ContentType: contentType,
				FileSize:    1024 * 1024, // 1MB
			}
			jsonBody, _ := json.Marshal(reqBody)

			req, _ := http.NewRequest("POST", "/media/presign", bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			// Should not return 400 for valid content types
			assert.NotEqual(t, http.StatusBadRequest, w.Code)
		})
	}
}

func TestGetExtensionFromContentType(t *testing.T) {
	tests := []struct {
		contentType string
		expected    string
	}{
		{"image/jpeg", ".jpg"},
		{"image/jpg", ".jpg"},
		{"image/png", ".png"},
		{"image/gif", ".gif"},
		{"image/webp", ".webp"},
		{"video/mp4", ".mp4"},
		{"video/quicktime", ".mov"},
		{"video/webm", ".webm"},
		{"application/pdf", ".pdf"},
		{"unknown/type", ".type"},
	}

	for _, tt := range tests {
		t.Run(tt.contentType, func(t *testing.T) {
			result := getExtensionFromContentType(tt.contentType)
			assert.Equal(t, tt.expected, result)
		})
	}
}
