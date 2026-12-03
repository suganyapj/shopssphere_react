package models

import "time"

type WebhookEvent struct {
    ID        uint      `json:"id" gorm:"primaryKey"`
    EventID   string    `json:"event_id" gorm:"uniqueIndex;not null"`
    EventType string    `json:"event_type" gorm:"not null"`
    CreatedAt time.Time `json:"created_at"`
}