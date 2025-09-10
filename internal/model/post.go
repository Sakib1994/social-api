// internal/model/post.go
package model

type CreatePostRequest struct {
	UserID   int64  `json:"user_id" binding:"required"`
	Content  string `json:"content"`
	MediaURL string `json:"media_url"`
	IsPublic bool   `json:"is_public"`
}

type PostResponse struct {
	PostID        int64  `json:"post_id"`
	UserID        int64  `json:"user_id"`
	Content       string `json:"content"`
	MediaURL      string `json:"media_url"`
	LikesCount    int32  `json:"likes_count"`
	CommentsCount int32  `json:"comments_count"`
	IsPublic      bool   `json:"is_public"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}
