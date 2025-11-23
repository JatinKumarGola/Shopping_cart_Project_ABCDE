package models

import (
	"time"
)

// User represents a user in the system
type User struct {
	ID        uint      `gorm:"primary_key" json:"id"`
	Username  string    `gorm:"unique;not null" json:"username"`
	Password  string    `gorm:"not null" json:"-"` // Don't return password in JSON
	Token     *string   `gorm:"unique" json:"-"` // Nullable token to allow multiple users without tokens
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Item represents a product/item in the store
type Item struct {
	ID          uint      `gorm:"primary_key" json:"id"`
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
	Price       float64   `gorm:"not null" json:"price"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Cart represents a shopping cart for a user
type Cart struct {
	ID        uint       `gorm:"primary_key" json:"id"`
	UserID    uint       `gorm:"not null;unique" json:"user_id"`
	User      User       `gorm:"foreignkey:UserID" json:"-"`
	CartItems []CartItem `gorm:"foreignkey:CartID" json:"cart_items"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// CartItem represents an item in a cart
type CartItem struct {
	ID        uint      `gorm:"primary_key" json:"id"`
	CartID    uint      `gorm:"not null" json:"cart_id"`
	ItemID    uint      `gorm:"not null" json:"item_id"`
	Item      Item      `gorm:"foreignkey:ItemID" json:"item"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Order represents an order placed by a user
type Order struct {
	ID         uint       `gorm:"primary_key" json:"id"`
	UserID     uint       `gorm:"not null" json:"user_id"`
	User       User       `gorm:"foreignkey:UserID" json:"-"`
	OrderItems []OrderItem `gorm:"foreignkey:OrderID" json:"order_items"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// OrderItem represents an item in an order
type OrderItem struct {
	ID        uint      `gorm:"primary_key" json:"id"`
	OrderID   uint      `gorm:"not null" json:"order_id"`
	ItemID    uint      `gorm:"not null" json:"item_id"`
	Item      Item      `gorm:"foreignkey:ItemID" json:"item"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// LoginRequest represents the login request payload
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// CreateUserRequest represents the user registration request payload
type CreateUserRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// CreateCartRequest represents the request to add items to cart
type CreateCartRequest struct {
	ItemIDs []uint `json:"item_ids" binding:"required"`
}

// CreateOrderRequest represents the request to create an order
type CreateOrderRequest struct {
	CartID uint `json:"cart_id" binding:"required"`
}



