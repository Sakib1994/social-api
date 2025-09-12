// internal/handler/web.go
package handler

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"

	"github.com/Sakib1994/social-api/internal/model"
	"github.com/Sakib1994/social-api/internal/repository"
	"github.com/Sakib1994/social-api/ui/layout"
	"github.com/Sakib1994/social-api/ui/layout/pages"
	"github.com/gin-gonic/gin"
)

type WebHandler struct {
	queries *repository.Queries
}

func NewWebHandler(queries *repository.Queries) *WebHandler {
	return &WebHandler{queries: queries}
}

func (h *WebHandler) Home(c *gin.Context) {
	c.Header("Content-Type", "text/html")
	c.HTML(http.StatusOK, "", layout.Page("Home-Page", pages.HomePage()))
}

func (h *WebHandler) RegisterPage(c *gin.Context) {
	c.Header("Content-Type", "text/html")
	c.HTML(http.StatusOK, "", layout.Page("Register-Page", pages.RegisterPage()))
	// pages.RegisterPage().Render(c.Request.Context(), c.Writer)
}

func (h *WebHandler) CreatePostPage(c *gin.Context) {
	c.Header("Content-Type", "text/html")
	c.HTML(http.StatusOK, "", layout.Page("Create-Post-Page", pages.CreatePostPage()))
	// pages.CreatePostPage().Render(c.Request.Context(), c.Writer)
}

func (h *WebHandler) SendMessagePage(c *gin.Context) {
	c.Header("Content-Type", "text/html")
	c.HTML(http.StatusOK, "", layout.Page("Send-Message-Page", pages.SendMessagePage()))
	// pages.SendMessagePage().Render(c.Request.Context(), c.Writer)
}

func (h *WebHandler) MessagesPage(c *gin.Context) {
	// Render empty messages page — will be filled via htmx
	c.Header("Content-Type", "text/html")
	c.HTML(http.StatusOK, "", layout.Page("Send-Message-Page", pages.MessagesPage([]model.MessageResponse{})))
	// pages.MessagesPage([]model.MessageResponse{}).Render(c.Request.Context(), c.Writer)
}

func (h *WebHandler) UserProfilePage(c *gin.Context) {
	userID, err := getUserIDFromParam(c)
	if err != nil {
		return
	}

	user, err := h.queries.GetUserByID(c, userID)
	if err != nil {
		c.String(http.StatusNotFound, "User not found")
		return
	}

	posts, err := h.queries.GetPostsByUserID(c, userID)
	if err != nil {
		c.String(http.StatusInternalServerError, "Failed to load posts")
		return
	}

	// Convert to model
	var postResponses []model.PostResponse
	for _, p := range posts {
		postResponses = append(postResponses, model.PostResponse{
			PostID:        p.PostID,
			UserID:        p.UserID,
			Content:       p.Content.String,
			MediaURL:      p.MediaUrl.String,
			LikesCount:    int32(p.LikesCount.Int64),
			CommentsCount: int32(p.CommentsCount.Int64),
			IsPublic:      p.IsPublic.Int64 != 0,
			CreatedAt:     p.CreatedAt.String,
			UpdatedAt:     p.UpdatedAt.String,
		})
	}

	c.Header("Content-Type", "text/html")
	pages.UserProfilePage(
		model.UserResponse{
			UserID:            user.UserID,
			Username:          user.Username,
			Email:             user.Email,
			FullName:          user.FullName.String,
			Bio:               user.Bio.String,
			ProfilePictureURL: user.ProfilePictureUrl.String,
			IsVerified:        user.IsVerified.Int64 != 0,
			CreatedAt:         user.CreatedAt.String,
			UpdatedAt:         user.UpdatedAt.String,
			LastSeen:          user.LastSeen.String,
			Status:            user.Status.String,
		},
		postResponses,
	).Render(c.Request.Context(), c.Writer)
}

// AJAX Handlers (for htmx)
func (h *WebHandler) CreateUserAJAX(c *gin.Context) {
	var req model.CreateUserRequest
	if err := c.ShouldBind(&req); err != nil {
		c.HTML(http.StatusBadRequest, "", `<div class="alert alert-error">Invalid input</div>`)
		return
	}

	user, err := h.queries.CreateUser(c, repository.CreateUserParams{
		Username:          req.Username,
		Email:             req.Email,
		PasswordHash:      req.Password,
		FullName:          sql.NullString{String: req.FullName, Valid: true},
		Bio:               sql.NullString{String: req.Bio, Valid: true},
		ProfilePictureUrl: sql.NullString{String: "", Valid: true},
	})
	if err != nil {
		c.HTML(http.StatusInternalServerError, "", `<div class="alert alert-error">Failed to create user</div>`)
		return
	}

	c.HTML(http.StatusOK, "", `<div class="alert alert-success">User created! ID: `+fmt.Sprint(user.UserID)+`</div>`)
}

func (h *WebHandler) CreatePostAJAX(c *gin.Context) {
	var req model.CreatePostRequest
	if err := c.ShouldBind(&req); err != nil {
		c.HTML(http.StatusBadRequest, "", `<div class="alert alert-error">Invalid input</div>`)
		return
	}

	post, err := h.queries.CreatePost(c, repository.CreatePostParams{
		UserID:   req.UserID,
		Content:  sql.NullString{String: req.Content, Valid: true},
		MediaUrl: sql.NullString{String: req.MediaURL, Valid: true},
		IsPublic: sql.NullInt64{Valid: true, Int64: convertBoolToInt(req.IsPublic)},
	})
	if err != nil {
		c.HTML(http.StatusInternalServerError, "", `<div class="alert alert-error">Failed to create post</div>`)
		return
	}

	c.HTML(http.StatusOK, "", `<div class="alert alert-success">Post created! ID: `+fmt.Sprint(post.PostID)+`</div>`)
}

func (h *WebHandler) SendMessageAJAX(c *gin.Context) {
	var req model.SendMessageRequestForm
	if err := c.ShouldBind(&req); err != nil {
		fmt.Printf("Error Value %v", err)
		c.HTML(http.StatusBadRequest, "", `<div class="alert alert-error">Invalid input</div>`)
		return
	}

	convo, err := h.queries.GetConversationBetween(c, repository.GetConversationBetweenParams{
		User1ID:   req.SenderID,
		User2ID:   req.RecipientID,
		User1ID_2: req.RecipientID,
		User2ID_2: req.SenderID,
	})
	if err != nil {
		convo, err = h.queries.CreateConversation(c, repository.CreateConversationParams{
			User1ID: req.SenderID,
			User2ID: req.RecipientID,
		})
		if err != nil {
			c.HTML(http.StatusInternalServerError, "", `<div class="alert alert-error">Failed to create conversation</div>`)
			return
		}
	}

	msg, err := h.queries.CreateMessage(c, repository.CreateMessageParams{
		ConversationID: convo.ConversationID,
		SenderID:       req.SenderID,
		Content:        req.Content,
		MediaUrl:       sql.NullString{String: req.MediaURL, Valid: true},
	})
	if err != nil {
		c.HTML(http.StatusInternalServerError, "", `<div class="alert alert-error">Failed to send message</div>`)
		return
	}

	c.HTML(http.StatusOK, "", `<div class="alert alert-success">Message sent! ID: `+fmt.Sprint(msg.MessageID)+`</div>`)
}

func (h *WebHandler) GetMessagesAJAX(c *gin.Context) {
	// Get conversationId from query param (sent via hx-vars)
	convoIDStr := c.Query("conversationId")
	convoID, err := strconv.ParseInt(convoIDStr, 10, 64)
	if err != nil {
		return
	}

	messages, err := h.queries.GetMessagesByConversation(c, convoID)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "", `<div class="alert alert-error">Failed to load messages</div>`)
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

	// Render just the messages container
	pages.MessagesPage(responses).Render(c.Request.Context(), c.Writer)
}
