package handlers

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"github.com/inshaquamar/shopping-cart-project/shopping-cart-backend/database"
	"github.com/inshaquamar/shopping-cart-project/shopping-cart-backend/models"
)

// Request body for creating a user
type CreateUserInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// CreateUser handles POST /users to create a new user
func CreateUser(c *gin.Context) {
	var input CreateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 1. Hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	// 2. Create the user object
	user := models.User{
		Username: input.Username,
		Password: string(hashedPassword),
	}

	// 3. Save the user to the database
	if result := database.DB.Create(&user); result.Error != nil {
		// Handle unique constraint error (e.g., username already exists)
		log.Printf("Error creating user: %v", result.Error)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to create user. Username might already exist."})
		return
	}

	// 4. Respond with success
	c.JSON(http.StatusCreated, gin.H{"message": "User created successfully", "user_id": user.ID, "username": user.Username})
}

// LoginInput defines the expected request body for POST /users/login
type LoginInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Login handles POST /users/login to authenticate a user and return a token
func Login(c *gin.Context) {
	var input LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 1. Find the user by username
	var user models.User
	if result := database.DB.Where("username = ?", input.Username).First(&user); result.Error != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		return
	}

	// 2. Check the password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		return
	}

	// 3. Generate a simple token (for demo purposes, using username + timestamp)
	token := input.Username + "_token_" + time.Now().Format("20060102150405")

	// 4. Update the user's token in the database
	user.Token = token
	if result := database.DB.Save(&user); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	// 5. Respond with success and token
	c.JSON(http.StatusOK, gin.H{
		"message":  "Login successful",
		"user_id":  user.ID,
		"username": user.Username,
		"token":    token,
	})
}

// ListUsers handles GET /users to list all users
func ListUsers(c *gin.Context) {
	var users []models.User

	// Fetch all users from the database
	if result := database.DB.Find(&users); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve users"})
		return
	}

	// Respond with the list of users (excluding passwords)
	c.JSON(http.StatusOK, gin.H{"users": users})
}