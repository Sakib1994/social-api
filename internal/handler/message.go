package handler

import (
	"database/sql"
	"net/http"

	"github.com/Sakib1994/social-api/internal/model"
	"github.com/Sakib1994/social-api/internal/repository"
	"github.com/gin-gonic/gin"
)

type MessageHandler struct {
	queries *repository.Queries
}

func NewMessageHandler(queries *repository.Queries) *MessageHandler {
	return &MessageHandler{queries: queries}
}

// SendMessage sends a message to another user
// @Summary Send a message
// @Description Send a direct message to another user (creates conversation if needed)
// @Tags Messages
// @Accept json
// @Produce json
// @Param message body model.SendMessageRequest true "Message data"
// @Success 201 {object} model.MessageResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/messages [post]
func (h *MessageHandler) SendMessage(c *gin.Context) {
	var req model.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get or create conversation
	convo, err := h.queries.GetConversationBetween(c, repository.GetConversationBetweenParams{
		User1ID:   req.SenderID,
		User2ID:   req.RecipientID,
		User1ID_2: req.RecipientID,
		User2ID_2: req.SenderID,
	})
	if err != nil {
		// Create new conversation
		convo, err = h.queries.CreateConversation(c, repository.CreateConversationParams{
			User1ID: req.SenderID,
			User2ID: req.RecipientID,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create conversation"})
			return
		}
	}

	// Create message
	msg, err := h.queries.CreateMessage(c, repository.CreateMessageParams{
		ConversationID: convo.ConversationID,
		SenderID:       req.SenderID,
		Content:        req.Content,
		MediaUrl:       sql.NullString{String: req.MediaURL, Valid: true},
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send message"})
		return
	}

	c.JSON(http.StatusCreated, model.MessageResponse{
		MessageID:      msg.MessageID,
		ConversationID: msg.ConversationID,
		SenderID:       msg.SenderID,
		Content:        msg.Content,
		MediaURL:       msg.MediaUrl.String,
		IsRead:         msg.IsRead.Int64 != 0,
		DeliveredAt:    msg.DeliveredAt.String,
		ReadAt:         msg.ReadAt.String,
		CreatedAt:      msg.CreatedAt.String,
	})
}

// GetMessages retrieves messages in a conversation
// @Summary Get conversation messages
// @Description Retrieve all messages in a conversation by conversation ID
// @Tags Messages
// @Produce json
// @Param conversation_id path int true "Conversation ID"
// @Success 200 {array} model.MessageResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/messages/conversation/{conversation_id} [get]
func (h *MessageHandler) GetMessages(c *gin.Context) {
	convoID, err := getConversationIDFromParam(c)
	if err != nil {
		return
	}

	messages, err := h.queries.GetMessagesByConversation(c, convoID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch messages"})
		return
	}

	var responses []model.MessageResponse
	for _, m := range messages {
		responses = append(responses, model.MessageResponse{
			MessageID:      m.MessageID,
			ConversationID: m.ConversationID,
			SenderID:       m.SenderID,
			Content:        m.Content,
			MediaURL:       m.MediaUrl.String,
			IsRead:         m.IsRead.Int64 != 0,
			DeliveredAt:    m.DeliveredAt.String,
			ReadAt:         m.ReadAt.String,
			CreatedAt:      m.CreatedAt.String,
		})
	}

	c.JSON(http.StatusOK, responses)
}
