package repositories

import (
	
	"gorm.io/gorm"
	"shopsphere_backend/config"
	"shopsphere_backend/models"
)

func AddToCart(cartItem *models.CartItem) error {
	result := config.DB.Create(cartItem)
	return result.Error
}

func GetCartByUserID(userID uint) ([]models.CartItem, error) {
	var cartItems []models.CartItem

	result := config.DB.
		Preload("Product").
		Where("user_id = ?", userID).
		Find(&cartItems)

	return cartItems, result.Error
}
func UpdateCartItemQuantity(userID uint, itemID uint, quantity int) error {
	result := config.DB.Model(&models.CartItem{}).
		Where("id = ? AND user_id = ?", itemID, userID).
		Update("quantity", quantity)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
func RemoveFromCart(userID uint, itemID uint) error {
	result := config.DB.
		Where("id = ? AND user_id = ?", itemID, userID).
		Delete(&models.CartItem{})

	return result.Error
}

func ClearCart(userID uint) error {
	result := config.DB.
		Where("user_id = ?", userID).
		Delete(&models.CartItem{})

	return result.Error
}
