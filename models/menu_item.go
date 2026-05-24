package models

import "time"

type MenuItem struct {
	ID           uint      `gorm:"column:id;primaryKey" json:"id"`
	Name         string    `json:"name" binding:"required"`
	Price        float64   `json:"price" binding:"required"`
	RestaurantID uint      `json:"restaurant_id"`
	CreatedAt    time.Time `gorm:"column:created_at" json:"created_at"`
}
