package models

import "time"

type User struct {
	// GORM will automatically manage the ID field
	ID        uint      `gorm:"primaryKey" json:"id"`            // int [cite: 26, 27]
	Username  string    `gorm:"unique;not null" json:"username"` // varchar [cite: 28, 29]
	Password  string    `gorm:"not null" json:"-"`               // varchar [cite: 30, 31] (We use '-' to omit it from JSON output)
	Token     string    `gorm:"unique" json:"token"`             // varchar [cite: 32, 33] (Used for session management)
	CartID    uint      `json:"cart_id"`                         // int [cite: 34, 35] (Foreign key to the User's active cart)
	CreatedAt time.Time `json:"created_at"`                      // timestamp [cite: 36, 37]
}

type Item struct {
	ID        uint      `gorm:"primaryKey" json:"id"` // int [cite: 64, 65]
	Name      string    `gorm:"not null" json:"name"` // varchar [cite: 66, 67]
	Status    string    `json:"status"`               // varchar [cite: 68, 69]
	CreatedAt time.Time `json:"created_at"`           // timestamp [cite: 70, 71]
}

type Cart struct {
	ID        uint      `gorm:"primaryKey" json:"id"`           // int [cite: 44, 45]
	UserID    uint      `gorm:"unique;not null" json:"user_id"` // int [cite: 46, 47] (Foreign key to the User)
	Name      string    `json:"name"`                           // varchar [cite: 52, 53]
	Status    string    `json:"status"`                         // varchar [cite: 54, 55] (e.g., "Active", "Checkout")
	CreatedAt time.Time `json:"created_at"`                     // timestamp [cite: 56, 57]

	// GORM Relationship: Cart has many CartItems
	CartItems []CartItem `gorm:"foreignKey:CartID"`
}

type CartItem struct {
	CartID uint `gorm:"primaryKey" json:"cart_id"` // int [cite: 59, 60]
	ItemID uint `gorm:"primaryKey" json:"item_id"` // int [cite: 62, 63]

	// GORM Associations
	Cart Cart `gorm:"foreignKey:CartID"`
	Item Item `gorm:"foreignKey:ItemID"`
}

type Order struct {
	ID        uint      `gorm:"primaryKey" json:"id"`    // int [cite: 39, 40]
	CartID    uint      `gorm:"not null" json:"cart_id"` // int [cite: 42, 43]
	UserID    uint      `gorm:"not null" json:"user_id"` // int [cite: 48, 49]
	CreatedAt time.Time `json:"created_at"`              // timestamp [cite: 50, 51]

	// GORM Relationship: Order has many CartItems (to preserve items at time of order)
	// You might want to copy CartItems structure or use a separate OrderItems table
	// for production, but for simplicity, we'll track cart_id and user_id.
}
