package database

import (
	"fmt"
	"log"

	"github.com/foodloose/backend/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var db *gorm.DB

// Connect establishes a connection to the database
func Connect(databaseURL string) (*gorm.DB, error) {
	var err error
	
	config := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	db, err = gorm.Open(postgres.Open(databaseURL), config)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database instance: %w", err)
	}

	// Set connection pool settings
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	log.Println("Database connection established")
	return db, nil
}

// GetDB returns the database instance
func GetDB() *gorm.DB {
	return db
}

// Close closes the database connection
func Close() error {
	if db != nil {
		sqlDB, err := db.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}

// Migrate runs database migrations
func Migrate(db *gorm.DB) error {
	log.Println("Running database migrations...")

	// Auto-migrate all models
	err := db.AutoMigrate(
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
	)

	if err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	// Create indexes
	if err := createIndexes(db); err != nil {
		return fmt.Errorf("failed to create indexes: %w", err)
	}

	log.Println("Database migrations completed successfully")
	return nil
}

// createIndexes creates additional indexes for performance
func createIndexes(db *gorm.DB) error {
	// Posts indexes
	db.Exec("CREATE INDEX IF NOT EXISTS idx_posts_created_at ON posts(created_at DESC)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_posts_author_created ON posts(author_id, created_at DESC)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_posts_status ON posts(status)")
	
	// Enable GIN index for tags (for array operations)
	db.Exec("CREATE INDEX IF NOT EXISTS idx_posts_tags_gin ON posts USING GIN(tags)")

	// Users indexes
	db.Exec("CREATE INDEX IF NOT EXISTS idx_users_handle ON users(handle)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_users_created_at ON users(created_at DESC)")

	// Recipes indexes
	db.Exec("CREATE INDEX IF NOT EXISTS idx_recipes_title ON recipes(title)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_recipes_owner_created ON recipes(owner_id, created_at DESC)")

	// Likes composite index
	db.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_likes_unique ON likes(post_id, user_id)")

	// Follows composite index
	db.Exec("CREATE INDEX IF NOT EXISTS idx_follows_follower ON follows(follower_id)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_follows_followee ON follows(followee_id)")

	// Notifications indexes
	db.Exec("CREATE INDEX IF NOT EXISTS idx_notifications_user_created ON notifications(user_id, created_at DESC)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_notifications_user_unread ON notifications(user_id, is_read, created_at DESC)")

	// Messages indexes
	db.Exec("CREATE INDEX IF NOT EXISTS idx_messages_conversation_created ON messages(conversation_id, created_at DESC)")

	// Cookbook entries composite index
	db.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_cookbook_unique ON cookbook_entries(user_id, recipe_id)")

	// Saved posts composite index
	db.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_saved_posts_unique ON saved_posts(user_id, post_id)")

	// Blocks composite index
	db.Exec("CREATE INDEX IF NOT EXISTS idx_blocks_blocker ON blocks(blocker_id)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_blocks_blocked ON blocks(blocked_id)")

	return nil
}

