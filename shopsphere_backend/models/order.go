package models

import "time"

type DeliveryAddress struct {
	FullName string `json:"fullName"`
	Phone    string `json:"phone"`
	House    string `json:"house"`
	Street   string `json:"street"`
	City     string `json:"city"`
	State    string `json:"state"`
	PinCode  string `json:"pinCode"`
}

type Order struct {
	ID            uint            `json:"id" gorm:"primaryKey"`
	UserID        uint            `json:"user_id" gorm:"not null;index"`
	TotalAmount   float64         `json:"total_amount" gorm:"not null"`
	Status        string          `json:"status" gorm:"not null;default:pending"`
	PaymentStatus string          `json:"payment_status" gorm:"not null;default:unpaid"`
	PaymentMethod string          `json:"payment_method" gorm:"default:online"`
	Items         []OrderItem     `json:"items" gorm:"foreignKey:OrderID"`
	Address       DeliveryAddress `json:"address" gorm:"embedded;embeddedPrefix:address_"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

type OrderItem struct {
	ID        uint    `json:"id" gorm:"primaryKey"`
	OrderID   uint    `json:"order_id" gorm:"not null;index"`
	ProductID uint    `json:"product_id" gorm:"not null"`
	Quantity  int     `json:"quantity" gorm:"not null"`
	Price     float64 `json:"price" gorm:"not null"`
	Product   Product `json:"product" gorm:"foreignKey:ProductID;references:ID"`
}
