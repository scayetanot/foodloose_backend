package handlers

import (
	"net/http"
	"strconv"

	"github.com/foodloose/backend/internal/middleware"
	"github.com/foodloose/backend/internal/models"
	"github.com/foodloose/backend/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type PostHandler struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewPostHandler(db *gorm.DB, redisClient *redis.Client) *PostHandler {
	return &PostHandler{
		db:    db,
		redis: redisClient,
	}
}

// CreatePostRequest represents the request to create a post
type CreatePostRequest struct {
	Title         string   `json:"title" binding:"required" example:"My homemade ramen"`
	Description   *string  `json:"description" example:"Quick recipe in 20 minutes"`
	MediaURL      string   `json:"mediaUrl" binding:"required" example:"https://cdn.foodapp.com/123.jpg"`
	MediaType     string   `json:"mediaType" binding:"required" example:"photo"` // "photo" or "video"
	Tags          []string `json:"tags"`
	RecipeID      *int64   `json:"recipeId"`
	Visibility    string   `json:"visibility" example:"public"`
	AllowComments bool     `json:"allowComments" example:"true"`
}

// CreateCommentRequest represents the request to create a comment
type CreateCommentRequest struct {
	Text            string `json:"text" binding:"required"`
	ParentCommentID *int64 `json:"parent_comment_id"`
}

// CreatePost godoc
// @Summary Create a new post
// @Description Create a new post
// @Tags posts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreatePostRequest true "Create post request"
// @Success 201 {object} models.Post
// @Failure 400 {object} utils.ErrorResponseBody
// @Router /posts [post]
func (h *PostHandler) CreatePost(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	var req CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_REQUEST", "Invalid request body", nil))
		return
	}

	// Validate media type
	if req.MediaType != "photo" && req.MediaType != "video" {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_TYPE", "Invalid media type. Must be 'photo' or 'video'", nil))
		return
	}

	// Set default visibility
	if req.Visibility == "" {
		req.Visibility = "public"
	}

	// Convert single mediaUrl to array for storage
	mediaURLs := []string{}
	if req.MediaURL != "" {
		mediaURLs = append(mediaURLs, req.MediaURL)
	}

	post := models.Post{
		AuthorID:      currentUser.ID,
		Type:          req.MediaType,
		Title:         &req.Title,
		Caption:       req.Description,
		MediaURLs:     pq.StringArray(mediaURLs),
		Tags:          pq.StringArray(req.Tags),
		RecipeID:      req.RecipeID,
		Visibility:    req.Visibility,
		AllowComments: req.AllowComments,
		Status:        "active",
	}

	if err := h.db.Create(&post).Error; err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to create post", nil))
		return
	}

	// Load author
	h.db.Preload("Author").Preload("Recipe").First(&post, post.ID)

	c.JSON(http.StatusCreated, post)
}

// GetPost godoc
// @Summary Get post by ID
// @Description Get a post by ID
// @Tags posts
// @Produce json
// @Security BearerAuth
// @Param id path int true "Post ID"
// @Success 200 {object} models.Post
// @Failure 404 {object} utils.ErrorResponseBody
// @Router /posts/{id} [get]
func (h *PostHandler) GetPost(c *gin.Context) {
	postID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_ID", "Invalid post ID", nil))
		return
	}

	var post models.Post
	if err := h.db.Preload("Author").Preload("Recipe").Where("id = ? AND status = ?", postID, "active").First(&post).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, utils.ErrorResponse("POST_NOT_FOUND", "Post not found", nil))
		} else {
			c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to fetch post", nil))
		}
		return
	}

	c.JSON(http.StatusOK, post)
}

// DeletePost godoc
// @Summary Delete a post
// @Description Delete a post (soft delete)
// @Tags posts
// @Produce json
// @Security BearerAuth
// @Param id path int true "Post ID"
// @Success 200 {object} map[string]string
// @Failure 403 {object} utils.ErrorResponseBody
// @Failure 404 {object} utils.ErrorResponseBody
// @Router /posts/{id} [delete]
func (h *PostHandler) DeletePost(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	postID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_ID", "Invalid post ID", nil))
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

	// Check if user is the author or admin
	if post.AuthorID != currentUser.ID && !currentUser.IsAdmin {
		c.JSON(http.StatusForbidden, utils.ErrorResponse("FORBIDDEN", "You don't have permission to delete this post", nil))
		return
	}

	// Soft delete using GORM's Delete (sets DeletedAt)
	if err := h.db.Delete(&post).Error; err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to delete post", nil))
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Post deleted successfully"})
}

// LikePost godoc
// @Summary Like a post
// @Description Like a post
// @Tags posts
// @Produce json
// @Security BearerAuth
// @Param id path int true "Post ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} utils.ErrorResponseBody
// @Router /posts/{id}/like [post]
func (h *PostHandler) LikePost(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	postID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_ID", "Invalid post ID", nil))
		return
	}

	// Check if already liked
	var existingLike models.Like
	if err := h.db.Where("post_id = ? AND user_id = ?", postID, currentUser.ID).First(&existingLike).Error; err == nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("ALREADY_LIKED", "Already liked this post", nil))
		return
	}

	// Create like
	like := models.Like{
		PostID: postID,
		UserID: currentUser.ID,
	}

	if err := h.db.Create(&like).Error; err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to like post", nil))
		return
	}

	// Increment like count
	h.db.Model(&models.Post{}).Where("id = ?", postID).UpdateColumn("like_count", gorm.Expr("like_count + ?", 1))

	c.JSON(http.StatusOK, gin.H{"message": "Post liked successfully"})
}

// UnlikePost godoc
// @Summary Unlike a post
// @Description Unlike a post
// @Tags posts
// @Produce json
// @Security BearerAuth
// @Param id path int true "Post ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} utils.ErrorResponseBody
// @Router /posts/{id}/like [delete]
func (h *PostHandler) UnlikePost(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	postID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_ID", "Invalid post ID", nil))
		return
	}

	result := h.db.Where("post_id = ? AND user_id = ?", postID, currentUser.ID).Delete(&models.Like{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to unlike post", nil))
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("NOT_LIKED", "Post not liked", nil))
		return
	}

	// Decrement like count
	h.db.Model(&models.Post{}).Where("id = ?", postID).UpdateColumn("like_count", gorm.Expr("like_count - ?", 1))

	c.JSON(http.StatusOK, gin.H{"message": "Post unliked successfully"})
}

// GetComments godoc
// @Summary Get post comments
// @Description Get comments for a post
// @Tags posts
// @Produce json
// @Security BearerAuth
// @Param id path int true "Post ID"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Success 200 {object} map[string]interface{}
// @Router /posts/{id}/comments [get]
func (h *PostHandler) GetComments(c *gin.Context) {
	postID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_ID", "Invalid post ID", nil))
		return
	}

	page, _ := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 64)
	pageSize, _ := strconv.ParseInt(c.DefaultQuery("page_size", "20"), 10, 64)
	offset := (page - 1) * pageSize

	var comments []models.Comment
	var total int64

	h.db.Model(&models.Comment{}).Where("post_id = ?", postID).Count(&total)
	h.db.Preload("User").Where("post_id = ?", postID).Order("created_at DESC").Limit(int(pageSize)).Offset(int(offset)).Find(&comments)

	c.JSON(http.StatusOK, utils.PaginatedResponse(comments, page, pageSize, total))
}

// CreateComment godoc
// @Summary Create a comment
// @Description Create a comment on a post
// @Tags posts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Post ID"
// @Param request body CreateCommentRequest true "Create comment request"
// @Success 201 {object} models.Comment
// @Failure 400 {object} utils.ErrorResponseBody
// @Router /posts/{id}/comments [post]
func (h *PostHandler) CreateComment(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	postID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_ID", "Invalid post ID", nil))
		return
	}

	var req CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_REQUEST", "Invalid request body", nil))
		return
	}

	comment := models.Comment{
		PostID:          postID,
		UserID:          currentUser.ID,
		Text:            req.Text,
		ParentCommentID: req.ParentCommentID,
	}

	if err := h.db.Create(&comment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to create comment", nil))
		return
	}

	// Increment comment count
	h.db.Model(&models.Post{}).Where("id = ?", postID).UpdateColumn("comment_count", gorm.Expr("comment_count + ?", 1))

	// Load user
	h.db.Preload("User").First(&comment, comment.ID)

	c.JSON(http.StatusCreated, comment)
}

// SavePost godoc
// @Summary Save a post
// @Description Save a post to user's saved collection
// @Tags posts
// @Produce json
// @Security BearerAuth
// @Param id path int true "Post ID"
// @Success 200 {object} map[string]string
// @Router /posts/{id}/save [post]
func (h *PostHandler) SavePost(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	postID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_ID", "Invalid post ID", nil))
		return
	}

	// Check if already saved
	var existingSave models.SavedPost
	if err := h.db.Where("post_id = ? AND user_id = ?", postID, currentUser.ID).First(&existingSave).Error; err == nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("ALREADY_SAVED", "Post already saved", nil))
		return
	}

	savedPost := models.SavedPost{
		PostID: postID,
		UserID: currentUser.ID,
	}

	if err := h.db.Create(&savedPost).Error; err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to save post", nil))
		return
	}

	// Increment save count
	h.db.Model(&models.Post{}).Where("id = ?", postID).UpdateColumn("save_count", gorm.Expr("save_count + ?", 1))

	c.JSON(http.StatusOK, gin.H{"message": "Post saved successfully"})
}

// UnsavePost godoc
// @Summary Unsave a post
// @Description Remove a post from user's saved collection
// @Tags posts
// @Produce json
// @Security BearerAuth
// @Param id path int true "Post ID"
// @Success 200 {object} map[string]string
// @Router /posts/{id}/save [delete]
func (h *PostHandler) UnsavePost(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	postID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_ID", "Invalid post ID", nil))
		return
	}

	result := h.db.Where("post_id = ? AND user_id = ?", postID, currentUser.ID).Delete(&models.SavedPost{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to unsave post", nil))
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("NOT_SAVED", "Post not saved", nil))
		return
	}

	// Decrement save count
	h.db.Model(&models.Post{}).Where("id = ?", postID).UpdateColumn("save_count", gorm.Expr("save_count - ?", 1))

	c.JSON(http.StatusOK, gin.H{"message": "Post unsaved successfully"})
}
