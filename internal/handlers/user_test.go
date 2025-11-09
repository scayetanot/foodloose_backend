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
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func createTestUser(db *gorm.DB, handle string, email string) *models.User {
	user := &models.User{
		FirebaseUID: "test-firebase-uid-" + handle,
		Handle:      handle,
		Name:        "Test User",
		Email:       email,
		IsAdmin:     false,
	}
	db.Create(user)
	return user
}

func setCurrentUser(c *gin.Context, user *models.User) {
	c.Set("user", user)
}

func TestUserHandler_GetMe_Success(t *testing.T) {
	db := setupTestDB(t)
	router := setupTestRouter()

	// Create test user
	testUser := createTestUser(db, "testuser", "test@example.com")

	handler := NewUserHandler(db, nil)

	router.GET("/users/me", func(c *gin.Context) {
		setCurrentUser(c, testUser)
		handler.GetMe(c)
	})

	req, _ := http.NewRequest("GET", "/users/me", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response models.User
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, testUser.Handle, response.Handle)
	assert.Equal(t, testUser.Email, response.Email)
}

func TestUserHandler_UpdateMe_Success(t *testing.T) {
	db := setupTestDB(t)
	router := setupTestRouter()

	testUser := createTestUser(db, "testuser", "test@example.com")

	handler := NewUserHandler(db, nil)

	router.PATCH("/users/me", func(c *gin.Context) {
		setCurrentUser(c, testUser)
		handler.UpdateMe(c)
	})

	newName := "Updated Name"
	newBio := "Updated bio"
	updateReq := UpdateUserRequest{
		Name: &newName,
		Bio:  &newBio,
	}
	jsonBody, _ := json.Marshal(updateReq)

	req, _ := http.NewRequest("PATCH", "/users/me", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response models.User
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, newName, response.Name)
	assert.Equal(t, newBio, *response.Bio)
}

func TestUserHandler_Follow_Success(t *testing.T) {
	db := setupTestDB(t)
	router := setupTestRouter()

	currentUser := createTestUser(db, "user1", "user1@example.com")
	targetUser := createTestUser(db, "user2", "user2@example.com")

	handler := NewUserHandler(db, nil)

	router.POST("/users/:id/follow", func(c *gin.Context) {
		setCurrentUser(c, currentUser)
		handler.Follow(c)
	})

	req, _ := http.NewRequest("POST", fmt.Sprintf("/users/%d/follow", targetUser.ID), nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	// Check if follow relationship was created
	var follow models.Follow
	err := db.Where("follower_id = ? AND followee_id = ?", currentUser.ID, targetUser.ID).First(&follow).Error
	assert.NoError(t, err)
}

func TestUserHandler_Unfollow_Success(t *testing.T) {
	db := setupTestDB(t)
	router := setupTestRouter()

	currentUser := createTestUser(db, "user1", "user1@example.com")
	targetUser := createTestUser(db, "user2", "user2@example.com")

	// Create follow relationship first
	follow := models.Follow{
		FollowerID: currentUser.ID,
		FolloweeID: targetUser.ID,
	}
	db.Create(&follow)

	handler := NewUserHandler(db, nil)

	router.DELETE("/users/:id/follow", func(c *gin.Context) {
		setCurrentUser(c, currentUser)
		handler.Unfollow(c)
	})

	req, _ := http.NewRequest("DELETE", fmt.Sprintf("/users/%d/follow", targetUser.ID), nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	// Check if follow relationship was deleted
	var deletedFollow models.Follow
	err := db.Where("follower_id = ? AND followee_id = ?", currentUser.ID, targetUser.ID).First(&deletedFollow).Error
	assert.Error(t, err) // Should not find the follow relationship
}

func TestUserHandler_Block_Success(t *testing.T) {
	db := setupTestDB(t)
	router := setupTestRouter()

	currentUser := createTestUser(db, "user1", "user1@example.com")
	targetUser := createTestUser(db, "user2", "user2@example.com")

	handler := NewUserHandler(db, nil)

	router.POST("/users/:id/block", func(c *gin.Context) {
		setCurrentUser(c, currentUser)
		handler.Block(c)
	})

	req, _ := http.NewRequest("POST", fmt.Sprintf("/users/%d/block", targetUser.ID), nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	// Check if block relationship was created
	var block models.Block
	err := db.Where("blocker_id = ? AND blocked_id = ?", currentUser.ID, targetUser.ID).First(&block).Error
	assert.NoError(t, err)
}
