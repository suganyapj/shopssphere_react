
package models

import "time"

type Invoice struct {
    ID            uint      `json:"id" gorm:"primaryKey"`
    InvoiceNumber string    `json:"invoice_number" gorm:"uniqueIndex;not null"`
    OrderID       uint      `json:"order_id" gorm:"uniqueIndex;not null"`
    UserID        uint      `json:"user_id" gorm:"not null;index"`
    Amount        float64   `json:"amount" gorm:"not null"`
    Currency      string    `json:"currency" gorm:"not null;default:INR"`
    PaymentMethod string    `json:"payment_method"`
    CreatedAt     time.Time `json:"created_at"`
}
