package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/inshaquamar/shopping-cart-project/shopping-cart-backend/middleware"
)

// getUserID is a helper function to safely retrieve the authenticated UserID from the Gin context
func getUserID(c *gin.Context) (uint, bool) {
	userIDInterface, exists := c.Get(middleware.UserIDKey)
	if !exists {
		// This should not happen if middleware is set up correctly
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User authentication context missing"})
		return 0, false
	}
	userID, ok := userIDInterface.(uint)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error retrieving User ID"})
		return 0, false
	}
	return userID, true
}

