// internal/handler/post.go
package handler

import (
	"database/sql"
	"net/http"

	"github.com/Sakib1994/social-api/internal/model"
	"github.com/Sakib1994/social-api/internal/repository"
	"github.com/gin-gonic/gin"
)

type PostHandler struct {
	queries *repository.Queries
}

func NewPostHandler(queries *repository.Queries) *PostHandler {
	return &PostHandler{queries: queries}
}

// CreatePost creates a new post for a user
// @Summary Create a new post
// @Description Create a post with content and optional media
// @Tags Posts
// @Accept json
// @Produce json
// @Param post body model.CreatePostRequest true "Post data"
// @Success 201 {object} model.PostResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/posts [post]
func (h *PostHandler) CreatePost(c *gin.Context) {
	var req model.CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	post, err := h.queries.CreatePost(c, repository.CreatePostParams{
		UserID:   req.UserID,
		Content:  sql.NullString{String: req.Content, Valid: true},
		MediaUrl: sql.NullString{String: req.MediaURL, Valid: true},
		IsPublic: sql.NullInt64{Int64: convertBoolToInt(req.IsPublic), Valid: true},
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create post"})
		return
	}

	c.JSON(http.StatusCreated, model.PostResponse{
		PostID:        post.PostID,
		UserID:        post.UserID,
		Content:       post.Content.String,
		MediaURL:      post.MediaUrl.String,
		LikesCount:    int32(post.LikesCount.Int64),
		CommentsCount: int32(post.CommentsCount.Int64),
		IsPublic:      post.IsPublic.Int64 != 0,
		CreatedAt:     post.CreatedAt.String,
		UpdatedAt:     post.UpdatedAt.String,
	})
}

// GetPostsByUser gets all posts by user ID
// @Summary Get posts by user
// @Description Retrieve all posts created by a specific user
// @Tags Posts
// @Produce json
// @Param user_id path int true "User ID"
// @Success 200 {array} model.PostResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/posts/user/{user_id} [get]
func (h *PostHandler) GetPostsByUser(c *gin.Context) {
	userID, err := getUserIDFromParam(c)
	if err != nil {
		return
	}

	posts, err := h.queries.GetPostsByUserID(c, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch posts"})
		return
	}

	var responses []model.PostResponse
	for _, p := range posts {
		responses = append(responses, model.PostResponse{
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

	c.JSON(http.StatusOK, responses)
}
