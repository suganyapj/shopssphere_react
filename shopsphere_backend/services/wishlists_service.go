
package services

import (
    "errors"

    "shopsphere_backend/models"
    "shopsphere_backend/repositories"
)

func AddToWishlist(userID uint, productID uint) error {

    // Check whether the product exists
    _, err := repositories.GetProductByID(int(productID))
    if err != nil {
        return errors.New("product not found")
    }

    // Get the user's existing wishlist
    wishlistItems, err := repositories.GetWishlistByUserID(userID)
    if err != nil {
        return err
    }

    // Prevent duplicate products
    for _, item := range wishlistItems {
        if item.ProductID == productID {
            return errors.New("product already exists in wishlist")
        }
    }

    // Create wishlist item
    wishlistItem := models.WishlistItem{
        UserID:    userID,
        ProductID: productID,
    }

    return repositories.AddToWishlist(&wishlistItem)
}

func GetWishlist(userID uint) ([]models.WishlistItem, error) {
    return repositories.GetWishlistByUserID(userID)
}

func RemoveWishlistItem(userID uint, itemID uint) error {
    return repositories.RemoveFromWishlist(userID, itemID)
}

func ClearWishlist(userID uint) error {
    return repositories.ClearWishlist(userID)
}