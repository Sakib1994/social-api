// internal/model/message.go
package model

type SendMessageRequest struct {
	SenderID    int64  `json:"sender_id" binding:"required"`
	RecipientID int64  `json:"recipient_id" binding:"required"`
	Content     string `json:"content" binding:"required"`
	MediaURL    string `json:"media_url"`
}
type SendMessageRequestForm struct {
	SenderID    int64  `form:"sender_id" binding:"required"`
	RecipientID int64  `form:"recipient_id" binding:"required"`
	Content     string `form:"content" binding:"required"`
	MediaURL    string `form:"media_url"`
}

type MessageResponse struct {
	MessageID      int64  `json:"message_id"`
	ConversationID int64  `json:"conversation_id"`
	SenderID       int64  `json:"sender_id"`
	Content        string `json:"content"`
	MediaURL       string `json:"media_url"`
	IsRead         bool   `json:"is_read"`
	DeliveredAt    string `json:"delivered_at"`
	ReadAt         string `json:"read_at"`
	CreatedAt      string `json:"created_at"`
}
