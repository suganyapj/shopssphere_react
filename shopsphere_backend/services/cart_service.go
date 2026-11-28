
package services

import (
	"errors"

	"shopsphere_backend/models"
	"shopsphere_backend/repositories"

	"gorm.io/gorm"
)

// Add product to cart
func AddToCart(userID uint, productID uint, quantity int) error {

	if quantity <= 0 {
		return errors.New("quantity must be greater than zero")
	}

	// Check whether product exists
	_, err := repositories.GetProductByID(int(productID))

	if err != nil {
		return errors.New("product not found")
	}

	// Get existing cart items
	cartItems, err := repositories.GetCartByUserID(userID)

	if err != nil {
		return err
	}

	// Check whether product already exists in cart
	for _, item := range cartItems {
		if item.ProductID == productID {
			return repositories.UpdateCartItemQuantity(
				userID,
				item.ID,
				item.Quantity+quantity,
			)
		}
	}

	// Add new product
	cartItem := models.CartItem{
		UserID:    userID,
		ProductID: productID,
		Quantity:  quantity,
	}

	return repositories.AddToCart(&cartItem)
}

// Get customer cart
func GetCart(userID uint) ([]models.CartItem, error) {
	return repositories.GetCartByUserID(userID)
}

// Update cart quantity
func UpdateCartQuantity(userID uint, itemID uint, quantity int) error {

	if quantity <= 0 {
		return errors.New("quantity must be greater than zero")
	}

	return repositories.UpdateCartItemQuantity(userID, itemID, quantity)
}

// Remove cart item
func RemoveCartItem(userID uint, itemID uint) error {
	return repositories.RemoveFromCart(userID, itemID)
}

// Clear customer cart
func ClearCart(userID uint) error {
	return repositories.ClearCart(userID)
}

// Prevent unused import
var _ = gorm.ErrRecordNotFound
