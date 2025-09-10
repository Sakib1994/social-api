package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func getUserIDFromParam(c *gin.Context) (int64, error) {
	id := c.Param("user_id")
	var userID int64
	if _, err := fmt.Sscanf(id, "%d", &userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return 0, err
	}
	return userID, nil
}
func getConversationIDFromParam(c *gin.Context) (int64, error) {
	id := c.Param("conversation_id")
	var convoID int64
	if _, err := fmt.Sscanf(id, "%d", &convoID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid conversation ID"})
		return 0, err
	}
	return convoID, nil
}
func convertBoolToInt(isValid bool) int64 {
	if isValid {
		return 1
	}
	return 0
}
