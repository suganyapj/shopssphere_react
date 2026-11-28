
package repositories

import (
    "shopsphere_backend/config"
    "shopsphere_backend/models"
)

func AddToWishlist(item *models.WishlistItem) error {
    result := config.DB.Create(item)
    return result.Error
}

func GetWishlistByUserID(userID uint) ([]models.WishlistItem, error) {
    var wishlistItems []models.WishlistItem

    result := config.DB.
        Preload("Product").
        Where("user_id = ?", userID).
        Find(&wishlistItems)

    return wishlistItems, result.Error
}

func RemoveFromWishlist(userID uint, itemID uint) error {
    result := config.DB.
        Where("id = ? AND user_id = ?", itemID, userID).
        Delete(&models.WishlistItem{})

    return result.Error
}

func ClearWishlist(userID uint) error {
    result := config.DB.
        Where("user_id = ?", userID).
        Delete(&models.WishlistItem{})

    return result.Error
}
