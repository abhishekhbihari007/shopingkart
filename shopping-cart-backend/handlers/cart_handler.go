package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/inshaquamar/shopping-cart-project/shopping-cart-backend/database"
	"github.com/inshaquamar/shopping-cart-project/shopping-cart-backend/models"
)

// AddItemInput defines the expected request body for POST /carts
type AddItemInput struct {
	ItemID uint `json:"item_id" binding:"required"`
}

// CreateOrUpdateCart handles POST /carts to create a cart or add items to an existing one.
// A single user can have only a single cart.
func CreateOrUpdateCart(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		return // Error already handled in helper function
	}

	var input AddItemInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid item_id"})
		return
	}

	// 0. Validate that the item exists
	var item models.Item
	if result := database.DB.First(&item, input.ItemID); result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Item not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error checking item"})
		return
	}

	// 1. Find the User's active cart or create one
	var cart models.Cart
	// Try to find an existing active cart for the user (filter by status to avoid finding ordered carts)
	result := database.DB.Where("user_id = ? AND status = ?", userID, "Active").First(&cart)

	if result.Error == gorm.ErrRecordNotFound {
		// No cart exists, create a new one
		cart = models.Cart{
			UserID: userID,
			Status: "Active", // Custom status for an active cart
			Name:   "Shopping Cart",
		}
		if createResult := database.DB.Create(&cart); createResult.Error != nil {
			log.Printf("Error creating cart for user %d: %v", userID, createResult.Error)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create cart"})
			return
		}

		// Update the User's cart_id field (Optional but helpful for quick lookup)
		database.DB.Model(&models.User{}).Where("id = ?", userID).Update("cart_id", cart.ID)

	} else if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error checking cart"})
		return
	}

	// 2. Check if the item already exists in the cart to avoid duplicates (optional, depending on requirement)
	var cartItem models.CartItem
	checkResult := database.DB.Where("cart_id = ? AND item_id = ?", cart.ID, input.ItemID).First(&cartItem)

	if checkResult.Error == gorm.ErrRecordNotFound {
		// 3. Item not in cart, add it via the CartItem join table
		newCartItem := models.CartItem{
			CartID: cart.ID,
			ItemID: input.ItemID,
		}
		if addItemResult := database.DB.Create(&newCartItem); addItemResult.Error != nil {
			log.Printf("Error adding item %d to cart %d: %v", input.ItemID, cart.ID, addItemResult.Error)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add item to cart"})
			return
		}
	} else if checkResult.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error checking CartItem"})
		return
	}

	// 4. Respond
	c.JSON(http.StatusOK, gin.H{"message": "Item added to cart successfully", "cart_id": cart.ID})
}

// ListCarts handles GET /carts to list the contents of the authenticated user's cart.
func ListCarts(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		return // Error already handled in helper function
	}

	// 1. Find the User's active cart and eager load the CartItems (the items in the cart)
	var cart models.Cart
	result := database.DB.Preload("CartItems").Where("user_id = ? AND status = ?", userID, "Active").First(&cart)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "No active cart found for this user"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error fetching cart"})
		return
	}

	// 2. Optionally, eager load the Item details for the CartItems
	// This requires a preloading chain or separate query if the model relations aren't fully defined.
	// For simplicity for the frontend requirement ("show all the cart items (i.e. cart_id, item_id)"),
	// we can return the cart with the CartItems.

	c.JSON(http.StatusOK, gin.H{"cart": cart, "cart_items_count": len(cart.CartItems)})
}
