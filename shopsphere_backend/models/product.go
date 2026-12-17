package models

type Product struct {
	ID          int     `json:"id"`
	Name        string  `json:"name" binding:"required"`
	Price       float64 `json:"price" binding:"gt=0"`
	Category    string  `json:"category" binding:"required"`
	Rating      float64 `json:"rating" binding:"gte=0,lte=5"`
	Image       string  `json:"image" binding:"required"`
	Description string  `json:"description" binding:"required"`
	Stock       int     `json:"stock" binding:"gte=0" gorm:"not null;default:0"`
}

type ProductUpdate struct {
	Name        *string  `json:"name" binding:"omitempty,min=1"`
	Price       *float64 `json:"price" binding:"omitempty,gt=0"`
	Category    *string  `json:"category" binding:"omitempty,min=1"`
	Rating      *float64 `json:"rating" binding:"omitempty,gte=0,lte=5"`
	Image       *string  `json:"image" binding:"omitempty,min=1"`
	Description *string  `json:"description" binding:"omitempty,min=1"`
	Stock *int `json:"stock" binding:"omitempty,gte=0"`
}
