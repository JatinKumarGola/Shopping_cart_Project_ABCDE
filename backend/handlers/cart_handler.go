package handlers

import (
	"net/http"

	"backend/database"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// CreateCart handles creating/updating cart with items
func CreateCart(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req models.CreateCartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format: " + err.Error()})
		return
	}

	// Validate that item_ids is not empty
	if len(req.ItemIDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "item_ids array cannot be empty"})
		return
	}

	// Filter out invalid item IDs (0 or invalid values)
	validItemIDs := []uint{}
	for _, id := range req.ItemIDs {
		if id > 0 {
			validItemIDs = append(validItemIDs, id)
		}
	}

	if len(validItemIDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No valid item IDs provided"})
		return
	}

	// Get or create cart for user
	var cart models.Cart
	if err := database.DB.Where("user_id = ?", userID).First(&cart).Error; err != nil {
		// Cart doesn't exist, create new one
		cart = models.Cart{
			UserID: userID.(uint),
		}
		if err := database.DB.Create(&cart).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create cart"})
			return
		}
	}

	// Add items to cart (append, don't replace)
	for _, itemID := range validItemIDs {
		// Verify item exists
		var item models.Item
		if err := database.DB.Where("id = ?", itemID).First(&item).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Item not found", "item_id": itemID})
			return
		}

		// Check if item already exists in cart
		var existingCartItem models.CartItem
		if err := database.DB.Where("cart_id = ? AND item_id = ?", cart.ID, itemID).First(&existingCartItem).Error; err != nil {
			// Item doesn't exist in cart, add it
			cartItem := models.CartItem{
				CartID: cart.ID,
				ItemID: itemID,
			}
			if err := database.DB.Create(&cartItem).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add item to cart"})
				return
			}
		}
		// If item already exists, skip (or you could increment quantity if needed)
	}

	// Load cart with items
	database.DB.Preload("CartItems.Item").First(&cart, cart.ID)

	c.JSON(http.StatusOK, cart)
}

// ListCarts handles listing all carts
func ListCarts(c *gin.Context) {
	var carts []models.Cart
	if err := database.DB.Preload("CartItems.Item").Find(&carts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch carts"})
		return
	}

	c.JSON(http.StatusOK, carts)
}

// GetUserCart handles getting the current user's cart
func GetUserCart(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var cart models.Cart
	if err := database.DB.Preload("CartItems.Item").Where("user_id = ?", userID).First(&cart).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Cart not found"})
		return
	}

	c.JSON(http.StatusOK, cart)
}

