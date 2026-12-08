package models

import "time"

type Payment struct {
	ID                uint      `json:"id" gorm:"primaryKey"`
	OrderID           uint      `json:"order_id" gorm:"not null;index"`
	UserID            uint      `json:"user_id" gorm:"not null;index"`
	RazorpayOrderID   string    `json:"razorpay_order_id" gorm:"uniqueIndex;not null"`
	RazorpayPaymentID string    `json:"razorpay_payment_id"`
	Amount            float64   `json:"amount" gorm:"not null"`
	Currency          string    `json:"currency" gorm:"not null;default:INR"`
	Status            string    `json:"status" gorm:"not null;default:created"`
	Method            string    `json:"method"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}
