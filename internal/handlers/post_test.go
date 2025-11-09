package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/foodloose/backend/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func createTestPost(db *gorm.DB, authorID int64, postType string) *models.Post {
	post := &models.Post{
		AuthorID:      authorID,
		Type:          postType,
		Caption:       stringPtr("Test post caption"),
		MediaURLs:     pq.StringArray{"https://example.com/image.jpg"},
		Tags:          pq.StringArray{"test", "food"},
		Visibility:    "public",
		AllowComments: true,
		Status:        "active",
	}
	result := db.Create(post)
	if result.Error != nil {
		panic(fmt.Sprintf("Failed to create test post: %v", result.Error))
	}
	if post.ID == 0 {
		panic("Post ID is 0 after creation")
	}
	return post
}

func stringPtr(s string) *string {
	return &s
}

func TestPostHandler_CreatePost_Success(t *testing.T) {
	db := setupTestDB(t)
	router := setupTestRouter()

	testUser := createTestUser(db, "testuser", "test@example.com")

	handler := NewPostHandler(db, nil)

	router.POST("/posts", func(c *gin.Context) {
		setCurrentUser(c, testUser)
		handler.CreatePost(c)
	})

	description := "Quick recipe in 20 minutes"
	reqBody := CreatePostRequest{
		Title:         "My homemade ramen",
		Description:   &description,
		MediaURL:      "https://example.com/photo.jpg",
		MediaType:     "photo",
		Tags:          []string{"food", "delicious"},
		Visibility:    "public",
		AllowComments: true,
	}
	jsonBody, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/posts", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response models.Post
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, testUser.ID, response.AuthorID)
	assert.Equal(t, "photo", response.Type)
	assert.Equal(t, description, *response.Caption)
	assert.Equal(t, "My homemade ramen", *response.Title)
}

func TestPostHandler_CreatePost_InvalidType(t *testing.T) {
	db := setupTestDB(t)
	router := setupTestRouter()

	testUser := createTestUser(db, "testuser", "test@example.com")

	handler := NewPostHandler(db, nil)

	router.POST("/posts", func(c *gin.Context) {
		setCurrentUser(c, testUser)
		handler.CreatePost(c)
	})

	reqBody := CreatePostRequest{
		Title:      "Test Post",
		MediaURL:   "https://example.com/photo.jpg",
		MediaType:  "invalid_type",
		Visibility: "public",
	}
	jsonBody, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/posts", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestPostHandler_GetPost_Success(t *testing.T) {
	db := setupTestDB(t)
	router := setupTestRouter()

	testUser := createTestUser(db, "testuser", "test@example.com")
	testPost := createTestPost(db, testUser.ID, "photo")

	handler := NewPostHandler(db, nil)

	router.GET("/posts/:id", func(c *gin.Context) {
		setCurrentUser(c, testUser)
		handler.GetPost(c)
	})

	req, _ := http.NewRequest("GET", fmt.Sprintf("/posts/%d", testPost.ID), nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response models.Post
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, testPost.ID, response.ID)
	assert.Equal(t, testPost.AuthorID, response.AuthorID)
}

func TestPostHandler_LikePost_Success(t *testing.T) {
	db := setupTestDB(t)
	router := setupTestRouter()

	testUser := createTestUser(db, "testuser", "test@example.com")
	testPost := createTestPost(db, testUser.ID, "photo")

	handler := NewPostHandler(db, nil)

	router.POST("/posts/:id/like", func(c *gin.Context) {
		setCurrentUser(c, testUser)
		handler.LikePost(c)
	})

	req, _ := http.NewRequest("POST", fmt.Sprintf("/posts/%d/like", testPost.ID), nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// Verify like was created
	var like models.Like
	err := db.Where("post_id = ? AND user_id = ?", testPost.ID, testUser.ID).First(&like).Error
	assert.NoError(t, err)

	// Verify like count was incremented
	var updatedPost models.Post
	db.First(&updatedPost, testPost.ID)
	assert.Equal(t, 1, updatedPost.LikeCount)
}

func TestPostHandler_UnlikePost_Success(t *testing.T) {
	db := setupTestDB(t)
	router := setupTestRouter()

	testUser := createTestUser(db, "testuser", "test@example.com")
	testPost := createTestPost(db, testUser.ID, "photo")

	// Create like first
	like := models.Like{
		PostID: testPost.ID,
		UserID: testUser.ID,
	}
	db.Create(&like)
	db.Model(&testPost).Update("like_count", 1)

	handler := NewPostHandler(db, nil)

	router.DELETE("/posts/:id/like", func(c *gin.Context) {
		setCurrentUser(c, testUser)
		handler.UnlikePost(c)
	})

	req, _ := http.NewRequest("DELETE", fmt.Sprintf("/posts/%d/like", testPost.ID), nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// Verify like was deleted
	var deletedLike models.Like
	err := db.Where("post_id = ? AND user_id = ?", testPost.ID, testUser.ID).First(&deletedLike).Error
	assert.Error(t, err)

	// Verify like count was decremented
	var updatedPost models.Post
	db.First(&updatedPost, testPost.ID)
	assert.Equal(t, 0, updatedPost.LikeCount)
}

func TestPostHandler_CreateComment_Success(t *testing.T) {
	db := setupTestDB(t)
	router := setupTestRouter()

	testUser := createTestUser(db, "testuser", "test@example.com")
	testPost := createTestPost(db, testUser.ID, "photo")

	handler := NewPostHandler(db, nil)

	router.POST("/posts/:id/comments", func(c *gin.Context) {
		setCurrentUser(c, testUser)
		handler.CreateComment(c)
	})

	reqBody := CreateCommentRequest{
		Text: "Great post!",
	}
	jsonBody, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", fmt.Sprintf("/posts/%d/comments", testPost.ID), bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response models.Comment
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, testPost.ID, response.PostID)
	assert.Equal(t, testUser.ID, response.UserID)
	assert.Equal(t, "Great post!", response.Text)

	// Verify comment count was incremented
	var updatedPost models.Post
	db.First(&updatedPost, testPost.ID)
	assert.Equal(t, 1, updatedPost.CommentCount)
}

func TestPostHandler_SavePost_Success(t *testing.T) {
	db := setupTestDB(t)
	router := setupTestRouter()

	testUser := createTestUser(db, "testuser", "test@example.com")
	otherUser := createTestUser(db, "otheruser", "other@example.com")
	testPost := createTestPost(db, otherUser.ID, "photo")

	handler := NewPostHandler(db, nil)

	router.POST("/posts/:id/save", func(c *gin.Context) {
		setCurrentUser(c, testUser)
		handler.SavePost(c)
	})

	req, _ := http.NewRequest("POST", fmt.Sprintf("/posts/%d/save", testPost.ID), nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// Verify saved post was created
	var savedPost models.SavedPost
	err := db.Where("post_id = ? AND user_id = ?", testPost.ID, testUser.ID).First(&savedPost).Error
	assert.NoError(t, err)

	// Verify save count was incremented
	var updatedPost models.Post
	db.First(&updatedPost, testPost.ID)
	assert.Equal(t, 1, updatedPost.SaveCount)
}

func TestPostHandler_DeletePost_Success(t *testing.T) {
	db := setupTestDB(t)
	router := setupTestRouter()

	testUser := createTestUser(db, "testuser", "test@example.com")
	testPost := createTestPost(db, testUser.ID, "photo")

	handler := NewPostHandler(db, nil)

	router.DELETE("/posts/:id", func(c *gin.Context) {
		setCurrentUser(c, testUser)
		handler.DeletePost(c)
	})

	req, _ := http.NewRequest("DELETE", fmt.Sprintf("/posts/%d", testPost.ID), nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	// Verify the delete endpoint returns success
	assert.Equal(t, http.StatusOK, w.Code)

	// Verify post is not found in normal query (soft deleted)
	var normalPost models.Post
	err := db.First(&normalPost, testPost.ID).Error
	assert.Error(t, err) // Should not be found in normal query
	assert.Equal(t, gorm.ErrRecordNotFound, err)
}
