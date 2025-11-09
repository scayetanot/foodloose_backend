package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"github.com/lib/pq"
)

// JSONB is a custom type for PostgreSQL JSONB columns
type JSONB map[string]interface{}

func (j JSONB) Value() (driver.Value, error) {
	return json.Marshal(j)
}

func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = make(JSONB)
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, j)
}

// User represents a user in the system
type User struct {
	ID          int64      `json:"id" gorm:"primaryKey"`
	FirebaseUID string     `json:"firebase_uid" gorm:"uniqueIndex;not null"`
	Handle      string     `json:"handle" gorm:"uniqueIndex;not null"`
	Name        string     `json:"name" gorm:"not null"`
	Email       string     `json:"email" gorm:"uniqueIndex;not null"`
	AvatarURL   *string    `json:"avatar_url"`
	Bio         *string    `json:"bio"`
	IsAdmin     bool       `json:"is_admin" gorm:"default:false"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"-" gorm:"index"`
}

// Post represents a social media post
type Post struct {
	ID            int64          `json:"id" gorm:"primaryKey"`
	AuthorID      int64          `json:"author_id" gorm:"not null;index"`
	Author        *User          `json:"author,omitempty" gorm:"foreignKey:AuthorID"`
	Type          string         `json:"type" gorm:"not null"` // photo, video, recipe
	Title         *string        `json:"title"`
	Caption       *string        `json:"caption"`
	MediaURLs     pq.StringArray `json:"media_urls" gorm:"type:text[]" swaggertype:"array,string"`
	Tags          pq.StringArray `json:"tags" gorm:"type:text[];index:idx_posts_tags,type:gin" swaggertype:"array,string"`
	RecipeID      *int64         `json:"recipe_id" gorm:"index"`
	Recipe        *Recipe        `json:"recipe,omitempty" gorm:"foreignKey:RecipeID"`
	Visibility    string         `json:"visibility" gorm:"default:'public'"` // public, followers, private
	AllowComments bool           `json:"allow_comments" gorm:"default:true"`
	LikeCount     int            `json:"like_count" gorm:"default:0"`
	CommentCount  int            `json:"comment_count" gorm:"default:0"`
	SaveCount     int            `json:"save_count" gorm:"default:0"`
	Status        string         `json:"status" gorm:"default:'active'"` // active, hidden, deleted
	CreatedAt     time.Time      `json:"created_at" gorm:"index"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     *time.Time     `json:"-" gorm:"index"`
}

// Recipe represents a recipe
type Recipe struct {
	ID           int64      `json:"id" gorm:"primaryKey"`
	OwnerID      int64      `json:"owner_id" gorm:"not null;index"`
	Owner        *User      `json:"owner,omitempty" gorm:"foreignKey:OwnerID"`
	Title        string     `json:"title" gorm:"not null;index"`
	Description  *string    `json:"description"`
	Ingredients  JSONB      `json:"ingredients" gorm:"type:jsonb"`
	Steps        JSONB      `json:"steps" gorm:"type:jsonb"`
	PrepTime     *int       `json:"prep_time"` // in minutes
	CookTime     *int       `json:"cook_time"` // in minutes
	Servings     *int       `json:"servings"`
	Difficulty   *string    `json:"difficulty"` // easy, medium, hard
	ThumbnailURL *string    `json:"thumbnail_url"`
	IsPublic     bool       `json:"is_public" gorm:"default:true"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"-" gorm:"index"`
}

// CookbookEntry represents a saved recipe in a user's cookbook
type CookbookEntry struct {
	ID           int64     `json:"id" gorm:"primaryKey"`
	UserID       int64     `json:"user_id" gorm:"not null;index:idx_cookbook_user_recipe"`
	User         *User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
	RecipeID     int64     `json:"recipe_id" gorm:"not null;index:idx_cookbook_user_recipe"`
	Recipe       *Recipe   `json:"recipe,omitempty" gorm:"foreignKey:RecipeID"`
	SourceUserID *int64    `json:"source_user_id"` // User who shared this recipe
	SourceUser   *User     `json:"source_user,omitempty" gorm:"foreignKey:SourceUserID"`
	CreatedAt    time.Time `json:"created_at"`
}

// Comment represents a comment on a post
type Comment struct {
	ID              int64      `json:"id" gorm:"primaryKey"`
	PostID          int64      `json:"post_id" gorm:"not null;index"`
	Post            *Post      `json:"post,omitempty" gorm:"foreignKey:PostID"`
	UserID          int64      `json:"user_id" gorm:"not null;index"`
	User            *User      `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Text            string     `json:"text" gorm:"not null"`
	ParentCommentID *int64     `json:"parent_comment_id" gorm:"index"`
	ParentComment   *Comment   `json:"parent_comment,omitempty" gorm:"foreignKey:ParentCommentID"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	DeletedAt       *time.Time `json:"-" gorm:"index"`
}

// Like represents a like on a post
type Like struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	PostID    int64     `json:"post_id" gorm:"not null;index:idx_likes_post_user"`
	Post      *Post     `json:"post,omitempty" gorm:"foreignKey:PostID"`
	UserID    int64     `json:"user_id" gorm:"not null;index:idx_likes_post_user"`
	User      *User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
	CreatedAt time.Time `json:"created_at"`
}

// Follow represents a follow relationship
type Follow struct {
	FollowerID int64     `json:"follower_id" gorm:"primaryKey;index"`
	Follower   *User     `json:"follower,omitempty" gorm:"foreignKey:FollowerID"`
	FolloweeID int64     `json:"followee_id" gorm:"primaryKey;index"`
	Followee   *User     `json:"followee,omitempty" gorm:"foreignKey:FolloweeID"`
	CreatedAt  time.Time `json:"created_at"`
}

// Block represents a block relationship
type Block struct {
	BlockerID int64     `json:"blocker_id" gorm:"primaryKey;index"`
	Blocker   *User     `json:"blocker,omitempty" gorm:"foreignKey:BlockerID"`
	BlockedID int64     `json:"blocked_id" gorm:"primaryKey;index"`
	Blocked   *User     `json:"blocked,omitempty" gorm:"foreignKey:BlockedID"`
	CreatedAt time.Time `json:"created_at"`
}

// SavedPost represents a saved post
type SavedPost struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	UserID    int64     `json:"user_id" gorm:"not null;index:idx_saved_posts_user_post"`
	User      *User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
	PostID    int64     `json:"post_id" gorm:"not null;index:idx_saved_posts_user_post"`
	Post      *Post     `json:"post,omitempty" gorm:"foreignKey:PostID"`
	CreatedAt time.Time `json:"created_at"`
}

// Notification represents a notification
type Notification struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	UserID    int64     `json:"user_id" gorm:"not null;index"`
	User      *User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Type      string    `json:"type" gorm:"not null"` // like, comment, follow, mention
	ActorID   int64     `json:"actor_id" gorm:"not null"`
	Actor     *User     `json:"actor,omitempty" gorm:"foreignKey:ActorID"`
	PostID    *int64    `json:"post_id" gorm:"index"`
	Post      *Post     `json:"post,omitempty" gorm:"foreignKey:PostID"`
	CommentID *int64    `json:"comment_id"`
	Comment   *Comment  `json:"comment,omitempty" gorm:"foreignKey:CommentID"`
	IsRead    bool      `json:"is_read" gorm:"default:false;index"`
	CreatedAt time.Time `json:"created_at" gorm:"index"`
}

// Conversation represents a messaging conversation
type Conversation struct {
	ID           int64                      `json:"id" gorm:"primaryKey"`
	Participants []*ConversationParticipant `json:"participants,omitempty" gorm:"foreignKey:ConversationID"`
	Messages     []*Message                 `json:"messages,omitempty" gorm:"foreignKey:ConversationID"`
	CreatedAt    time.Time                  `json:"created_at"`
	UpdatedAt    time.Time                  `json:"updated_at"`
}

// ConversationParticipant represents a participant in a conversation
type ConversationParticipant struct {
	ConversationID int64         `json:"conversation_id" gorm:"primaryKey;index"`
	Conversation   *Conversation `json:"conversation,omitempty" gorm:"foreignKey:ConversationID"`
	UserID         int64         `json:"user_id" gorm:"primaryKey;index"`
	User           *User         `json:"user,omitempty" gorm:"foreignKey:UserID"`
	JoinedAt       time.Time     `json:"joined_at"`
}

// Message represents a message in a conversation
type Message struct {
	ID             int64         `json:"id" gorm:"primaryKey"`
	ConversationID int64         `json:"conversation_id" gorm:"not null;index"`
	Conversation   *Conversation `json:"conversation,omitempty" gorm:"foreignKey:ConversationID"`
	SenderID       int64         `json:"sender_id" gorm:"not null;index"`
	Sender         *User         `json:"sender,omitempty" gorm:"foreignKey:SenderID"`
	Text           *string       `json:"text"`
	MediaURL       *string       `json:"media_url"`
	CreatedAt      time.Time     `json:"created_at" gorm:"index"`
}

// Report represents a content report
type Report struct {
	ID         int64     `json:"id" gorm:"primaryKey"`
	ReporterID int64     `json:"reporter_id" gorm:"not null;index"`
	Reporter   *User     `json:"reporter,omitempty" gorm:"foreignKey:ReporterID"`
	TargetType string    `json:"target_type" gorm:"not null"` // post, comment, user
	TargetID   int64     `json:"target_id" gorm:"not null;index"`
	Reason     string    `json:"reason" gorm:"not null"`
	Notes      *string   `json:"notes"`
	Status     string    `json:"status" gorm:"default:'pending'"` // pending, reviewed, resolved
	CreatedAt  time.Time `json:"created_at" gorm:"index"`
	UpdatedAt  time.Time `json:"updated_at"`
}
