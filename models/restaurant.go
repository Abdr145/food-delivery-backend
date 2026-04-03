package models

import "gorm.io/gorm"

type Restaurant struct {
	gorm.Model
	Name      string     `json:"name" binding:"required"`
	Address   string     `json:"address" binding:"required"`
	Phone     string     `json:"phone"`
	MenuItems []MenuItem `json:"menu_items" gorm:"foreignKey:RestaurantID"`
}
