// internal/handler/user.go
package handler

import (
	"database/sql"
	"fmt"
	"net/http"

	"github.com/Sakib1994/social-api/internal/model"
	"github.com/Sakib1994/social-api/internal/repository"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	queries *repository.Queries
}

func NewUserHandler(queries *repository.Queries) *UserHandler {
	return &UserHandler{queries: queries}
}

// CreateUser creates a new user account
// @Summary Create a new user
// @Description Create a new user with username, email, and password
// @Tags Users
// @Accept json
// @Produce json
// @Param user body model.CreateUserRequest true "User data"
// @Success 201 {object} model.UserResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req model.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// Add bcrypt here
	user, err := h.queries.CreateUser(c, repository.CreateUserParams{
		Username:          req.Username,
		Email:             req.Email,
		PasswordHash:      req.Password, // ⚠️ In real app, hash this!
		FullName:          sql.NullString{String: req.FullName, Valid: true},
		Bio:               sql.NullString{String: req.Bio, Valid: true},
		ProfilePictureUrl: sql.NullString{String: req.ProfilePictureURL, Valid: true},
		IsVerified:        sql.NullInt64{Int64: 0, Valid: true},
		Status:            sql.NullString{String: "offline", Valid: true},
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	c.JSON(http.StatusCreated, model.UserResponse{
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
	})
}

// GetUser retrieves a user by ID
// @Summary Get user by ID
// @Description Get user details by user ID
// @Tags Users
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} model.UserResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/v1/users/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	id := c.Param("id")
	var userID int64
	if _, err := fmt.Sscanf(id, "%d", &userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	user, err := h.queries.GetUserByID(c, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, model.UserResponse{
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
	})
}
