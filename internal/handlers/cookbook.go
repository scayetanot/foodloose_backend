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

type CookbookHandler struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewCookbookHandler(db *gorm.DB, redisClient *redis.Client) *CookbookHandler {
	return &CookbookHandler{
		db:    db,
		redis: redisClient,
	}
}

// GetCookbook godoc
// @Summary Get user's cookbook
// @Description Get all recipes in user's cookbook
// @Tags cookbook
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Success 200 {object} map[string]interface{}
// @Router /cookbook [get]
func (h *CookbookHandler) GetCookbook(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	page, _ := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 64)
	pageSize, _ := strconv.ParseInt(c.DefaultQuery("page_size", "20"), 10, 64)
	offset := (page - 1) * pageSize

	var entries []models.CookbookEntry
	var total int64

	h.db.Model(&models.CookbookEntry{}).Where("user_id = ?", currentUser.ID).Count(&total)
	h.db.Preload("Recipe").Preload("Recipe.Owner").Preload("SourceUser").
		Where("user_id = ?", currentUser.ID).
		Order("created_at DESC").
		Limit(int(pageSize)).
		Offset(int(offset)).
		Find(&entries)

	c.JSON(http.StatusOK, utils.PaginatedResponse(entries, page, pageSize, total))
}

// AddToCookbook godoc
// @Summary Add recipe to cookbook
// @Description Add a recipe to user's cookbook
// @Tags cookbook
// @Produce json
// @Security BearerAuth
// @Param recipeId path int true "Recipe ID"
// @Success 200 {object} models.CookbookEntry
// @Failure 400 {object} utils.ErrorResponseBody
// @Router /cookbook/{recipeId} [post]
func (h *CookbookHandler) AddToCookbook(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	recipeID, err := strconv.ParseInt(c.Param("recipeId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_ID", "Invalid recipe ID", nil))
		return
	}

	// Check if recipe exists
	var recipe models.Recipe
	if err := h.db.Where("id = ?", recipeID).First(&recipe).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, utils.ErrorResponse("RECIPE_NOT_FOUND", "Recipe not found", nil))
		} else {
			c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to fetch recipe", nil))
		}
		return
	}

	// Check if already in cookbook
	var existingEntry models.CookbookEntry
	if err := h.db.Where("user_id = ? AND recipe_id = ?", currentUser.ID, recipeID).First(&existingEntry).Error; err == nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("ALREADY_IN_COOKBOOK", "Recipe already in cookbook", nil))
		return
	}

	entry := models.CookbookEntry{
		UserID:       currentUser.ID,
		RecipeID:     recipeID,
		SourceUserID: &recipe.OwnerID,
	}

	if err := h.db.Create(&entry).Error; err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to add to cookbook", nil))
		return
	}

	// Load relations
	h.db.Preload("Recipe").Preload("Recipe.Owner").Preload("SourceUser").First(&entry, entry.ID)

	c.JSON(http.StatusOK, entry)
}

// RemoveFromCookbook godoc
// @Summary Remove recipe from cookbook
// @Description Remove a recipe from user's cookbook
// @Tags cookbook
// @Produce json
// @Security BearerAuth
// @Param recipeId path int true "Recipe ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} utils.ErrorResponseBody
// @Router /cookbook/{recipeId} [delete]
func (h *CookbookHandler) RemoveFromCookbook(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	recipeID, err := strconv.ParseInt(c.Param("recipeId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_ID", "Invalid recipe ID", nil))
		return
	}

	result := h.db.Where("user_id = ? AND recipe_id = ?", currentUser.ID, recipeID).Delete(&models.CookbookEntry{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to remove from cookbook", nil))
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("NOT_IN_COOKBOOK", "Recipe not in cookbook", nil))
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Recipe removed from cookbook"})
}

