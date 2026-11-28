
package models

import "time"

type WishlistItem struct {
    ID        uint      `json:"id" gorm:"primaryKey"`
    UserID    uint      `json:"user_id" gorm:"not null;uniqueIndex:idx_user_wishlist_product"`
    ProductID uint      `json:"product_id" gorm:"not null;uniqueIndex:idx_user_wishlist_product"`
    CreatedAt time.Time `json:"created_at"`

    User    User    `json:"-" gorm:"foreignKey:UserID"`
    Product Product `json:"product" gorm:"foreignKey:ProductID"`
}
