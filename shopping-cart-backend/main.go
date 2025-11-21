package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/inshaquamar/shopping-cart-project/shopping-cart-backend/database"
	"github.com/inshaquamar/shopping-cart-project/shopping-cart-backend/handlers"
	"github.com/inshaquamar/shopping-cart-project/shopping-cart-backend/middleware"
)

func main() {
	database.InitDB()
	r := gin.Default()

	// --- Public Routes (No Auth required) ---
	r.POST("/users", handlers.CreateUser)
	r.GET("/users", handlers.ListUsers)  // List all users
	r.POST("/users/login", handlers.Login)
	r.GET("/items", handlers.ListItems) // Public endpoint for listing items

	// --- Protected Routes Group (Requires Auth Token) ---
	protected := r.Group("/")
	protected.Use(middleware.AuthRequired())
	{
		// Item Creation (Admin/Store Owner action)
		protected.POST("/items", handlers.CreateItem)

		// Cart Endpoints
		protected.POST("/carts", handlers.CreateOrUpdateCart) // Handles adding items
		protected.GET("/carts", handlers.ListCarts)           // Lists items in the user's cart

		// Order Endpoints (FINAL BACKEND STEP)
		protected.POST("/orders", handlers.CreateOrder) // Checkout
		protected.GET("/orders", handlers.ListOrders)   // Order History
	}

	log.Fatal(r.Run(":8080"))
}
