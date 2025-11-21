package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/inshaquamar/shopping-cart-project/shopping-cart-backend/database"
	"github.com/inshaquamar/shopping-cart-project/shopping-cart-backend/models"
)

// CreateOrderInput defines the expected request body for POST /orders
type CreateOrderInput struct {
	CartID *uint `json:"cart_id"` // Optional: if not provided, uses user's active cart
}

// CreateOrder handles POST /orders to convert a cart to an order.
// According to requirement: "POST /orders Pass the cart id to convert it to an order"
// If cart_id is not provided, it uses the user's active cart.
func CreateOrder(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		return
	}

	var input CreateOrderInput
	// cart_id is optional - if not provided, we'll use the active cart
	// Ignore binding errors since cart_id is optional and empty body is valid
	_ = c.ShouldBindJSON(&input)

	var cart models.Cart
	var result *gorm.DB

	// 1. Find the cart - either by provided cart_id or user's active cart
	if input.CartID != nil {
		// Use provided cart_id, but verify it belongs to the user
		result = database.DB.Where("id = ? AND user_id = ? AND status = ?", *input.CartID, userID, "Active").First(&cart)
	} else {
		// Use user's active cart (backward compatible behavior)
		result = database.DB.Where("user_id = ? AND status = ?", userID, "Active").First(&cart)
	}

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			c.JSON(http.StatusBadRequest, gin.H{"error": "No active cart found to convert to an order."})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error fetching cart"})
		return
	}

	// 2. Check if the cart has items
	var cartItemsCount int64
	database.DB.Model(&models.CartItem{}).Where("cart_id = ?", cart.ID).Count(&cartItemsCount)
	if cartItemsCount == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot create order from an empty cart."})
		return
	}

	// 3. Perform the conversion inside a GORM Transaction for atomicity
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		// a. Create the new Order record
		newOrder := models.Order{
			CartID: cart.ID,
			UserID: userID,
		}
		if createResult := tx.Create(&newOrder); createResult.Error != nil {
			return createResult.Error // Rollback will happen automatically
		}

		// b. Mark the Cart as 'Checked Out' or 'Ordered'
		if updateCartResult := tx.Model(&cart).Update("status", "Ordered"); updateCartResult.Error != nil {
			return updateCartResult.Error // Rollback
		}

		// c. Clear the cart_id on the user to allow creation of a new cart
		if updateUserResult := tx.Model(&models.User{}).Where("id = ?", userID).Update("cart_id", nil); updateUserResult.Error != nil {
			return updateUserResult.Error // Rollback
		}

		// Note: For simplicity, we are keeping the cart items tied to the original cart_id.
		// In a complex system, you would copy cart_items to an order_items table.

		// If everything is successful, commit the transaction (return nil)
		return nil
	})

	if err != nil {
		log.Printf("Order creation transaction failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to finalize order due to a system error."})
		return
	}

	// 4. Respond with success
	c.JSON(http.StatusCreated, gin.H{"message": "Order placed successfully", "order_id": cart.ID})
}

// ListOrders handles GET /orders to list all placed orders for the authenticated user.
func ListOrders(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		return
	}

	var orders []models.Order
	// Find all orders associated with the user ID
	if result := database.DB.Where("user_id = ?", userID).Find(&orders); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve order history"})
		return
	}

	// Respond with the list of orders
	// The frontend only needs the Order IDs, as specified in the prompt.
	c.JSON(http.StatusOK, gin.H{"orders": orders})
}
