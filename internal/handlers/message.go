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

type MessageHandler struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewMessageHandler(db *gorm.DB, redisClient *redis.Client) *MessageHandler {
	return &MessageHandler{
		db:    db,
		redis: redisClient,
	}
}

// CreateConversationRequest represents the request to create a conversation
type CreateConversationRequest struct {
	ParticipantIDs []int64 `json:"participant_ids" binding:"required"`
}

// SendMessageRequest represents the request to send a message
type SendMessageRequest struct {
	Text     *string `json:"text"`
	MediaURL *string `json:"media_url"`
}

// GetConversations godoc
// @Summary Get user conversations
// @Description Get all conversations for the authenticated user
// @Tags messaging
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Success 200 {object} map[string]interface{}
// @Router /conversations [get]
func (h *MessageHandler) GetConversations(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	page, _ := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 64)
	pageSize, _ := strconv.ParseInt(c.DefaultQuery("page_size", "20"), 10, 64)
	offset := (page - 1) * pageSize

	// Get conversation IDs where user is a participant
	var conversationIDs []int64
	h.db.Model(&models.ConversationParticipant{}).
		Where("user_id = ?", currentUser.ID).
		Pluck("conversation_id", &conversationIDs)

	var conversations []models.Conversation
	var total int64

	query := h.db.Model(&models.Conversation{}).Where("id IN ?", conversationIDs)
	query.Count(&total)
	query.Preload("Participants").Preload("Participants.User").
		Order("updated_at DESC").
		Limit(int(pageSize)).
		Offset(int(offset)).
		Find(&conversations)

	c.JSON(http.StatusOK, utils.PaginatedResponse(conversations, page, pageSize, total))
}

// CreateConversation godoc
// @Summary Create a new conversation
// @Description Create a new conversation with specified participants
// @Tags messaging
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateConversationRequest true "Create conversation request"
// @Success 201 {object} models.Conversation
// @Failure 400 {object} utils.ErrorResponseBody
// @Router /conversations [post]
func (h *MessageHandler) CreateConversation(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	var req CreateConversationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_REQUEST", "Invalid request body", nil))
		return
	}

	// Add current user to participants if not already included
	participantIDs := req.ParticipantIDs
	hasCurrentUser := false
	for _, id := range participantIDs {
		if id == currentUser.ID {
			hasCurrentUser = true
			break
		}
	}
	if !hasCurrentUser {
		participantIDs = append(participantIDs, currentUser.ID)
	}

	// Create conversation
	conversation := models.Conversation{}
	if err := h.db.Create(&conversation).Error; err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to create conversation", nil))
		return
	}

	// Add participants
	for _, userID := range participantIDs {
		participant := models.ConversationParticipant{
			ConversationID: conversation.ID,
			UserID:         userID,
		}
		h.db.Create(&participant)
	}

	// Load participants
	h.db.Preload("Participants").Preload("Participants.User").First(&conversation, conversation.ID)

	c.JSON(http.StatusCreated, conversation)
}

// GetMessages godoc
// @Summary Get conversation messages
// @Description Get messages for a specific conversation
// @Tags messaging
// @Produce json
// @Security BearerAuth
// @Param id path int true "Conversation ID"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(50)
// @Success 200 {object} map[string]interface{}
// @Router /conversations/{id}/messages [get]
func (h *MessageHandler) GetMessages(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	conversationID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_ID", "Invalid conversation ID", nil))
		return
	}

	// Verify user is a participant
	var participant models.ConversationParticipant
	if err := h.db.Where("conversation_id = ? AND user_id = ?", conversationID, currentUser.ID).First(&participant).Error; err != nil {
		c.JSON(http.StatusForbidden, utils.ErrorResponse("FORBIDDEN", "You are not a participant in this conversation", nil))
		return
	}

	page, _ := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 64)
	pageSize, _ := strconv.ParseInt(c.DefaultQuery("page_size", "50"), 10, 64)
	offset := (page - 1) * pageSize

	var messages []models.Message
	var total int64

	query := h.db.Model(&models.Message{}).Where("conversation_id = ?", conversationID)
	query.Count(&total)
	query.Preload("Sender").
		Order("created_at DESC").
		Limit(int(pageSize)).
		Offset(int(offset)).
		Find(&messages)

	c.JSON(http.StatusOK, utils.PaginatedResponse(messages, page, pageSize, total))
}

// SendMessage godoc
// @Summary Send a message
// @Description Send a message in a conversation
// @Tags messaging
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Conversation ID"
// @Param request body SendMessageRequest true "Send message request"
// @Success 201 {object} models.Message
// @Failure 400 {object} utils.ErrorResponseBody
// @Router /conversations/{id}/messages [post]
func (h *MessageHandler) SendMessage(c *gin.Context) {
	currentUser, err := middleware.GetCurrentUser(c)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse("UNAUTHORIZED", "User not authenticated", nil))
		return
	}

	conversationID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_ID", "Invalid conversation ID", nil))
		return
	}

	// Verify user is a participant
	var participant models.ConversationParticipant
	if err := h.db.Where("conversation_id = ? AND user_id = ?", conversationID, currentUser.ID).First(&participant).Error; err != nil {
		c.JSON(http.StatusForbidden, utils.ErrorResponse("FORBIDDEN", "You are not a participant in this conversation", nil))
		return
	}

	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_REQUEST", "Invalid request body", nil))
		return
	}

	if req.Text == nil && req.MediaURL == nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("INVALID_REQUEST", "Message must have text or media", nil))
		return
	}

	message := models.Message{
		ConversationID: conversationID,
		SenderID:       currentUser.ID,
		Text:           req.Text,
		MediaURL:       req.MediaURL,
	}

	if err := h.db.Create(&message).Error; err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("DATABASE_ERROR", "Failed to send message", nil))
		return
	}

	// Update conversation updated_at
	h.db.Model(&models.Conversation{}).Where("id = ?", conversationID).Update("updated_at", gorm.Expr("NOW()"))

	// Load sender
	h.db.Preload("Sender").First(&message, message.ID)

	c.JSON(http.StatusCreated, message)
}

