package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/inshaquamar/shopping-cart-project/shopping-cart-backend/database"
	"github.com/inshaquamar/shopping-cart-project/shopping-cart-backend/models"
)

// CreateItemInput defines the expected request body for POST /items
type CreateItemInput struct {
	Name   string `json:"name" binding:"required"`
	Status string `json:"status"` // Optional, e.g., "Active", "Inactive"
}

// CreateItem handles POST /items to create a new product item.
// This is currently protected by AuthRequired middleware in main.go.
func CreateItem(c *gin.Context) {
	var input CreateItemInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 1. Create the item object
	item := models.Item{
		Name:      input.Name,
		Status:    input.Status,
		CreatedAt: time.Now(),
	}

	// 2. Save the item to the database
	if result := database.DB.Create(&item); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create item"})
		return
	}

	// 3. Respond with success
	c.JSON(http.StatusCreated, gin.H{
		"message": "Item created successfully",
		"item_id": item.ID,
		"name":    item.Name,
	})
}

// ListItems handles GET /items to retrieve all products.
// This endpoint is meant to be public so the user can see items before logging in.
func ListItems(c *gin.Context) {
	var items []models.Item

	// Fetch all items from the database
	if result := database.DB.Find(&items); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve items"})
		return
	}

	// Respond with the list of items
	c.JSON(http.StatusOK, gin.H{"items": items})
}
