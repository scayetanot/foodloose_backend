package handlers

import (
	"net/http"
	"strconv"

	"github.com/foodloose/backend/internal/middleware"
	"github.com/foodloose/backend/internal/models"
	"github.com/foodloose/backend/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type FeedHandler struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewFeedHandler(db *gorm.DB, redisClient *redis.Client) *FeedHandler {
	return &FeedHandler{
		db:    db,
		redis: redisClient,
	}
}

// GetFeed godoc
// @Summary Get user feed
// @Description Get personalized feed for the authenticated user
// @Tags feed
// @Produce json
// @Security BearerAuth
// @Param offset query int false "Offset" default(0)
// @Param limit query int false "Limit" default(20)
// @Success 200 {object} map[string]interface{}
// @Router /posts [get]
func (h *FeedHandler) GetFeed(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	offset, _ := strconv.ParseInt(c.DefaultQuery("offset", "0"), 10, 64)
	limit, _ := strconv.ParseInt(c.DefaultQuery("limit", "20"), 10, 64)

	// Get IDs of users that current user follows
	var followedUserIDs []int64
	h.db.Model(&models.Follow{}).
		Where("follower_id = ?", currentUser.ID).
		Pluck("followee_id", &followedUserIDs)

	// Include current user's posts
	followedUserIDs = append(followedUserIDs, currentUser.ID)

	var posts []models.Post
	var total int64

	query := h.db.Model(&models.Post{}).
		Where("author_id IN ? AND status = ? AND visibility IN ?", followedUserIDs, "active", []string{"public", "followers"})

	query.Count(&total)
	query.Preload("Author").Preload("Recipe").
		Order("created_at DESC").
		Limit(int(limit)).
		Offset(int(offset)).
		Find(&posts)

	nextOffset := offset + limit
	c.JSON(http.StatusOK, gin.H{
		"posts":      posts,
		"nextOffset": nextOffset,
	})
}

// GetTrending godoc
// @Summary Get trending posts
// @Description Get trending posts based on engagement
// @Tags feed
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Success 200 {object} map[string]interface{}
// @Router /feed/trending [get]
func (h *FeedHandler) GetTrending(c *gin.Context) {
	page, _ := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 64)
	pageSize, _ := strconv.ParseInt(c.DefaultQuery("page_size", "20"), 10, 64)
	offset := (page - 1) * pageSize

	var posts []models.Post
	var total int64

	// Get posts from last 7 days, ordered by engagement
	query := h.db.Model(&models.Post{}).
		Where("status = ? AND visibility = ? AND created_at > NOW() - INTERVAL '7 days'", "active", "public")

	query.Count(&total)
	query.Preload("Author").Preload("Recipe").
		Order("(like_count * 3 + comment_count * 2 + save_count) DESC, created_at DESC").
		Limit(int(pageSize)).
		Offset(int(offset)).
		Find(&posts)

	c.JSON(http.StatusOK, utils.PaginatedResponse(posts, page, pageSize, total))
}

// GetExplore godoc
// @Summary Get explore feed
// @Description Get explore feed with diverse content
// @Tags feed
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Success 200 {object} map[string]interface{}
// @Router /explore [get]
func (h *FeedHandler) GetExplore(c *gin.Context) {
	page, _ := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 64)
	pageSize, _ := strconv.ParseInt(c.DefaultQuery("page_size", "20"), 10, 64)
	offset := (page - 1) * pageSize

	var posts []models.Post
	var total int64

	query := h.db.Model(&models.Post{}).
		Where("status = ? AND visibility = ?", "active", "public")

	query.Count(&total)
	query.Preload("Author").Preload("Recipe").
		Order("created_at DESC").
		Limit(int(pageSize)).
		Offset(int(offset)).
		Find(&posts)

	c.JSON(http.StatusOK, utils.PaginatedResponse(posts, page, pageSize, total))
}

// GetPostsByTag godoc
// @Summary Get posts by tag
// @Description Get posts filtered by a specific tag
// @Tags feed
// @Produce json
// @Security BearerAuth
// @Param tag path string true "Tag name"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Success 200 {object} map[string]interface{}
// @Router /tags/{tag}/posts [get]
func (h *FeedHandler) GetPostsByTag(c *gin.Context) {
	tag := c.Param("tag")
	page, _ := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 64)
	pageSize, _ := strconv.ParseInt(c.DefaultQuery("page_size", "20"), 10, 64)
	offset := (page - 1) * pageSize

	var posts []models.Post
	var total int64

	// Use PostgreSQL array contains operator
	query := h.db.Model(&models.Post{}).
		Where("status = ? AND visibility = ? AND ? = ANY(tags)", "active", "public", tag)

	query.Count(&total)
	query.Preload("Author").Preload("Recipe").
		Order("created_at DESC").
		Limit(int(pageSize)).
		Offset(int(offset)).
		Find(&posts)

	c.JSON(http.StatusOK, utils.PaginatedResponse(posts, page, pageSize, total))
}

// GetSuggestedUsers godoc
// @Summary Get suggested users to follow
// @Description Get user suggestions based on activity
// @Tags feed
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Limit" default(10)
// @Success 200 {object} map[string]interface{}
// @Router /suggested/users [get]
func (h *FeedHandler) GetSuggestedUsers(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	limit, _ := strconv.ParseInt(c.DefaultQuery("limit", "10"), 10, 64)

	// Get users that current user is already following
	var followedUserIDs []int64
	h.db.Model(&models.Follow{}).
		Where("follower_id = ?", currentUser.ID).
		Pluck("followee_id", &followedUserIDs)

	// Exclude current user and already followed users
	excludeIDs := append(followedUserIDs, currentUser.ID)

	var users []models.User
	h.db.Where("id NOT IN ?", excludeIDs).
		Order("created_at DESC").
		Limit(int(limit)).
		Find(&users)

	c.JSON(http.StatusOK, gin.H{"data": users})
}

// GetSuggestedRecipes godoc
// @Summary Get suggested recipes
// @Description Get recipe suggestions
// @Tags feed
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Limit" default(10)
// @Success 200 {object} map[string]interface{}
// @Router /suggested/recipes [get]
func (h *FeedHandler) GetSuggestedRecipes(c *gin.Context) {
	limit, _ := strconv.ParseInt(c.DefaultQuery("limit", "10"), 10, 64)

	var recipes []models.Recipe
	h.db.Preload("Owner").
		Where("is_public = ?", true).
		Order("created_at DESC").
		Limit(int(limit)).
		Find(&recipes)

	c.JSON(http.StatusOK, gin.H{"data": recipes})
}
