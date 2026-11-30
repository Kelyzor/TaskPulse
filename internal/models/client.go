package models

import "time"

type Client struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    uint      `json:"user_id" gorm:"index;not null"`
	Name      string    `json:"name" gorm:"size:255;not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateClientInput struct {
	Name string `json:"name" binding:"required,min=1,max=255"`
}

type UpdateClientInput struct {
	Name string `json:"name" binding:"required,min=1,max=255"`
}
