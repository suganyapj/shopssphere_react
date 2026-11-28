
package controllers

import (
    "net/http"
    "strconv"

    "shopsphere_backend/services"

    "github.com/gin-gonic/gin"
)

func AddToWishlist(c *gin.Context) {
    userID, ok := getAuthenticatedUserID(c)
    if !ok {
        c.JSON(http.StatusUnauthorized, gin.H{
            "error": "Unauthorized user",
        })
        return
    }

    var request struct {
        ProductID uint `json:"product_id" binding:"required"`
    }

    if err := c.ShouldBindJSON(&request); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Valid product_id is required",
        })
        return
    }

    err := services.AddToWishlist(userID, request.ProductID)
    if err != nil {
        status := http.StatusInternalServerError

        if err.Error() == "product not found" ||
            err.Error() == "product already exists in wishlist" {
            status = http.StatusBadRequest
        }

        c.JSON(status, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusCreated, gin.H{
        "message": "Product added to wishlist successfully",
    })
}

func GetWishlist(c *gin.Context) {
    userID, ok := getAuthenticatedUserID(c)
    if !ok {
        c.JSON(http.StatusUnauthorized, gin.H{
            "error": "Unauthorized user",
        })
        return
    }

    wishlist, err := services.GetWishlist(userID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Failed to retrieve wishlist",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "wishlist": wishlist,
    })
}

func RemoveWishlistItem(c *gin.Context) {
    userID, ok := getAuthenticatedUserID(c)
    if !ok {
        c.JSON(http.StatusUnauthorized, gin.H{
            "error": "Unauthorized user",
        })
        return
    }

    itemID, err := strconv.ParseUint(c.Param("id"), 10, 32)
    if err != nil || itemID == 0 {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid wishlist item ID",
        })
        return
    }

    err = services.RemoveWishlistItem(userID, uint(itemID))
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Failed to remove wishlist item",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Wishlist item removed successfully",
    })
}

func ClearWishlist(c *gin.Context) {
    userID, ok := getAuthenticatedUserID(c)
    if !ok {
        c.JSON(http.StatusUnauthorized, gin.H{
            "error": "Unauthorized user",
        })
        return
    }

    err := services.ClearWishlist(userID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Failed to clear wishlist",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Wishlist cleared successfully",
    })
}
