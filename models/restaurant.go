package models

import "time"

type Restaurant struct {
	ID        uint       `gorm:"column:id;primaryKey" json:"id"`
	Name      string     `json:"name" binding:"required"`
	Address   string     `json:"address" binding:"required"`
	Phone     string     `json:"phone"`
	MenuItems []MenuItem `json:"menu_items" gorm:"foreignKey:RestaurantID"`
	CreatedAt time.Time  `gorm:"column:created_at" json:"created_at"`
}
