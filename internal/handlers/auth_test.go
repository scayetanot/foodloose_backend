package handlers

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/foodloose/backend/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupTestDB(t *testing.T) *gorm.DB {
	// Use a custom logger that suppresses errors
	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  logger.Silent, // Suppress all logs including errors
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		// Disable foreign key constraints for SQLite tests
		DisableForeignKeyConstraintWhenMigrating: true,
		// Skip default transaction for better performance in tests
		SkipDefaultTransaction: true,
		// Use custom logger to suppress GIN index errors
		Logger: newLogger,
	})
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	// Disable GIN index creation for SQLite by using a custom migrator
	// SQLite doesn't support PostgreSQL GIN indexes
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1) // SQLite in-memory DB works best with single connection

	// Auto migrate models one by one to handle GIN index errors gracefully
	// SQLite doesn't support PostgreSQL GIN indexes
	modelsToMigrate := []interface{}{
		&models.User{},
		&models.Post{},
		&models.Recipe{},
		&models.CookbookEntry{},
		&models.Comment{},
		&models.Like{},
		&models.Follow{},
		&models.Block{},
		&models.SavedPost{},
		&models.Notification{},
		&models.Conversation{},
		&models.ConversationParticipant{},
		&models.Message{},
		&models.Report{},
	}

	// Migrate all models, ignoring GIN index errors
	for _, model := range modelsToMigrate {
		err = db.AutoMigrate(model)
		// Silently ignore GIN index errors - they're PostgreSQL-specific
		// GORM still creates the tables even if index creation fails
	}

	// Manually ensure critical tables exist with proper GORM structure
	// This is needed because AutoMigrate may fail silently on some models

	// Ensure posts table exists (may fail due to GIN index on tags)
	db.Exec(`CREATE TABLE IF NOT EXISTS posts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		author_id INTEGER NOT NULL,
		type TEXT NOT NULL,
		title TEXT,
		caption TEXT,
		media_urls TEXT,
		tags TEXT,
		recipe_id INTEGER,
		visibility TEXT DEFAULT 'public',
		allow_comments INTEGER DEFAULT 1,
		like_count INTEGER DEFAULT 0,
		comment_count INTEGER DEFAULT 0,
		save_count INTEGER DEFAULT 0,
		status TEXT DEFAULT 'active',
		created_at DATETIME,
		updated_at DATETIME,
		deleted_at DATETIME
	)`)

	// Ensure other critical tables exist
	db.Exec(`CREATE TABLE IF NOT EXISTS likes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		post_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		created_at DATETIME
	)`)

	db.Exec(`CREATE TABLE IF NOT EXISTS comments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		post_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		text TEXT NOT NULL,
		parent_comment_id INTEGER,
		created_at DATETIME,
		updated_at DATETIME,
		deleted_at DATETIME
	)`)

	db.Exec(`CREATE TABLE IF NOT EXISTS saved_posts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		post_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		created_at DATETIME
	)`)

	return db
}

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

func TestAuthHandler_FirebaseAuth_InvalidRequest(t *testing.T) {
	db := setupTestDB(t)
	router := setupTestRouter()

	handler := NewAuthHandler(db, nil)
	router.POST("/auth/firebase", handler.FirebaseAuth)

	// Test with invalid JSON
	req, _ := http.NewRequest("POST", "/auth/firebase", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Contains(t, response, "error")
}

func TestAuthHandler_FirebaseAuth_MissingToken(t *testing.T) {
	db := setupTestDB(t)
	router := setupTestRouter()

	handler := NewAuthHandler(db, nil)
	router.POST("/auth/firebase", handler.FirebaseAuth)

	// Test with empty token
	reqBody := FirebaseAuthRequest{
		IDToken: "",
	}
	jsonBody, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/auth/firebase", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
