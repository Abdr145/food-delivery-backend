package models

import "gorm.io/gorm"

type MenuItem struct {
	gorm.Model
	Name         string  `json:"name" binding:"required"`
	Price        float64 `json:"price" binding:"required"`
	RestaurantID uint    `json:"restaurant_id"`
}
