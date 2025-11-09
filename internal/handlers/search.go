package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/foodloose/backend/internal/models"
	"github.com/foodloose/backend/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type SearchHandler struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewSearchHandler(db *gorm.DB, redisClient *redis.Client) *SearchHandler {
	return &SearchHandler{
		db:    db,
		redis: redisClient,
	}
}

// SearchResponse represents the search response
type SearchResponse struct {
	Users   []models.User   `json:"users"`
	Posts   []models.Post   `json:"posts"`
	Recipes []models.Recipe `json:"recipes"`
}

// Search godoc
// @Summary Search across the platform
// @Description Search for users, posts, recipes, and lessons
// @Tags search
// @Produce json
// @Security BearerAuth
// @Param q query string true "Search query"
// @Param type query string false "Search type (post, recipe, lesson, or comma-separated)" default(post,recipe,lesson)
// @Param offset query int false "Offset" default(0)
// @Param limit query int false "Limit per type" default(20)
// @Success 200 {object} SearchResponse
// @Router /search [get]
func (h *SearchHandler) Search(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_QUERY", "Search query is required", nil))
		return
	}

	searchType := c.DefaultQuery("type", "post,recipe,lesson")
	offset, _ := strconv.ParseInt(c.DefaultQuery("offset", "0"), 10, 64)
	limit, _ := strconv.ParseInt(c.DefaultQuery("limit", "20"), 10, 64)

	response := SearchResponse{
		Users:   []models.User{},
		Posts:   []models.Post{},
		Recipes: []models.Recipe{},
	}

	searchPattern := "%" + query + "%"
	types := strings.Split(searchType, ",")

	// Check if we should search each type
	shouldSearchPosts := contains(types, "post") || contains(types, "all")
	shouldSearchRecipes := contains(types, "recipe") || contains(types, "all")
	shouldSearchUsers := contains(types, "user") || contains(types, "all")

	// Search posts
	if shouldSearchPosts {
		h.db.Preload("Author").
			Where("(title ILIKE ? OR caption ILIKE ?) AND status = ? AND visibility = ?",
				searchPattern, searchPattern, "active", "public").
			Offset(int(offset)).
			Limit(int(limit)).
			Find(&response.Posts)
	}

	// Search recipes
	if shouldSearchRecipes {
		h.db.Preload("Owner").
			Where("(title ILIKE ? OR description ILIKE ?) AND is_public = ?",
				searchPattern, searchPattern, true).
			Offset(int(offset)).
			Limit(int(limit)).
			Find(&response.Recipes)
	}

	// Search users
	if shouldSearchUsers {
		h.db.Where("name ILIKE ? OR handle ILIKE ?", searchPattern, searchPattern).
			Offset(int(offset)).
			Limit(int(limit)).
			Find(&response.Users)
	}

	nextOffset := offset + limit
	c.JSON(http.StatusOK, gin.H{
		"results":    response,
		"nextOffset": nextOffset,
	})
}

// Helper function to check if a slice contains a string
func contains(slice []string, str string) bool {
	for _, s := range slice {
		if strings.TrimSpace(s) == str {
			return true
		}
	}
	return false
}
