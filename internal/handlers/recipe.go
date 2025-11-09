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

type RecipeHandler struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewRecipeHandler(db *gorm.DB, redisClient *redis.Client) *RecipeHandler {
	return &RecipeHandler{
		db:    db,
		redis: redisClient,
	}
}

// CreateRecipeRequest represents the request to create a recipe
type CreateRecipeRequest struct {
	Title       string   `json:"title" binding:"required" example:"Homemade ramen"`
	Description *string  `json:"description"`
	Ingredients []string `json:"ingredients" binding:"required" example:"noodles,broth,egg"`
	Steps       []string `json:"steps" binding:"required" example:"Boil water,Add noodles,Serve"`
	ImageURL    *string  `json:"imageUrl" example:"https://cdn.foodapp.com/ramen.jpg"`
	PrepTime    *int     `json:"prepTime"`
	CookTime    *int     `json:"cookTime"`
	Servings    *int     `json:"servings"`
	Difficulty  *string  `json:"difficulty"`
	Price       *float64 `json:"price"`
	IsPublic    bool     `json:"isPublic"`
}

// CreateRecipe godoc
// @Summary Create a new recipe
// @Description Create a new recipe
// @Tags recipes
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateRecipeRequest true "Create recipe request"
// @Success 201 {object} models.Recipe
// @Failure 400 {object} utils.ErrorResponseBody
// @Router /recipes [post]
func (h *RecipeHandler) CreateRecipe(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	var req CreateRecipeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_REQUEST", "Invalid request body", nil))
		return
	}

	// Convert string arrays to JSONB
	ingredientsJSON := make(map[string]interface{})
	for i, ing := range req.Ingredients {
		ingredientsJSON[strconv.Itoa(i)] = ing
	}

	stepsJSON := make(map[string]interface{})
	for i, step := range req.Steps {
		stepsJSON[strconv.Itoa(i)] = step
	}

	recipe := models.Recipe{
		OwnerID:      currentUser.ID,
		Title:        req.Title,
		Description:  req.Description,
		Ingredients:  models.JSONB(ingredientsJSON),
		Steps:        models.JSONB(stepsJSON),
		PrepTime:     req.PrepTime,
		CookTime:     req.CookTime,
		Servings:     req.Servings,
		Difficulty:   req.Difficulty,
		ThumbnailURL: req.ImageURL,
		IsPublic:     req.IsPublic,
	}

	if err := h.db.Create(&recipe).Error; err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to create recipe", nil))
		return
	}

	// Load owner
	h.db.Preload("Owner").First(&recipe, recipe.ID)

	c.JSON(http.StatusCreated, recipe)
}

// GetRecipe godoc
// @Summary Get recipe by ID
// @Description Get a recipe by ID
// @Tags recipes
// @Produce json
// @Security BearerAuth
// @Param id path int true "Recipe ID"
// @Success 200 {object} models.Recipe
// @Failure 404 {object} utils.ErrorResponseBody
// @Router /recipes/{id} [get]
func (h *RecipeHandler) GetRecipe(c *gin.Context) {
	recipeID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_ID", "Invalid recipe ID", nil))
		return
	}

	var recipe models.Recipe
	if err := h.db.Preload("Owner").Where("id = ?", recipeID).First(&recipe).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, utils.ErrorResponse("RECIPE_NOT_FOUND", "Recipe not found", nil))
		} else {
			c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to fetch recipe", nil))
		}
		return
	}

	// Check if recipe is public or user is the owner
	currentUser, _ := middleware.GetCurrentUser(c)
	if !recipe.IsPublic && (currentUser == nil || recipe.OwnerID != currentUser.ID) {
		c.JSON(http.StatusForbidden, utils.ErrorResponse("FORBIDDEN", "Recipe is private", nil))
		return
	}

	c.JSON(http.StatusOK, recipe)
}
