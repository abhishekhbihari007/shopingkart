package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/inshaquamar/shopping-cart-project/shopping-cart-backend/database"
	"github.com/inshaquamar/shopping-cart-project/shopping-cart-backend/models"
)

// UserIDKey is the key used to store the UserID in the Gin context
const UserIDKey = "userID"

// AuthRequired checks for a valid token in the request header and authenticates the user.
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Get the token from the Authorization header (e.g., "Bearer YOUR_TOKEN")
		token := c.GetHeader("Authorization")

		// Strip "Bearer " prefix if present
		if strings.HasPrefix(token, "Bearer ") {
			token = strings.TrimPrefix(token, "Bearer ")
		}

		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization token required"})
			return
		}

		// 2. Look up the user by the token
		var user models.User
		result := database.DB.Where("token = ?", token).First(&user)

		if result.Error != nil {
			if result.Error == gorm.ErrRecordNotFound {
				// Token is invalid or expired (for this basic implementation)
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
				return
			}
			// Other database error
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Authentication database error"})
			return
		}

		// 3. Store the authenticated UserID in the Gin context for handlers to use
		c.Set(UserIDKey, user.ID)

		// 4. Continue to the next handler/middleware
		c.Next()
	}
}
