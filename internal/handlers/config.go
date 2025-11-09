package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ConfigHandler struct{}

func NewConfigHandler() *ConfigHandler {
	return &ConfigHandler{}
}

// ConfigResponse represents the configuration response
type ConfigResponse struct {
	MaxUploadSize int64    `json:"max_upload_size" example:"10485760"`
	AllowedTypes  []string `json:"allowed_types" example:"image/jpeg,image/png,video/mp4"`
	Features      Features `json:"features"`
}

type Features struct {
	Messaging bool `json:"messaging" example:"true"`
	Recipes   bool `json:"recipes" example:"true"`
	Stories   bool `json:"stories" example:"false"`
}

// GetConfig godoc
// @Summary Get application configuration
// @Description Get public application configuration
// @Tags config
// @Produce json
// @Success 200 {object} ConfigResponse
// @Router /config [get]
func (h *ConfigHandler) GetConfig(c *gin.Context) {
	config := ConfigResponse{
		MaxUploadSize: 10 * 1024 * 1024, // 10MB
		AllowedTypes:  []string{"image/jpeg", "image/png", "image/gif", "video/mp4", "video/quicktime"},
		Features: Features{
			Messaging: true,
			Recipes:   true,
			Stories:   false,
		},
	}

	c.JSON(http.StatusOK, config)
}

