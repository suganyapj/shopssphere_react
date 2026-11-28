
package models

import "time"

type CartItem struct {
    ID        uint      `json:"id" gorm:"primaryKey"`
    UserID    uint      `json:"user_id" gorm:"not null;uniqueIndex:idx_user_product"`
    ProductID uint      `json:"product_id" gorm:"not null;uniqueIndex:idx_user_product"`
    Quantity  int       `json:"quantity" gorm:"not null;default:1"`

    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`

    User    User    `json:"-" gorm:"foreignKey:UserID"`
    Product Product `json:"product" gorm:"foreignKey:ProductID"`
}
