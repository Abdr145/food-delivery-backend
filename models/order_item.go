package models

import "time"

type OrderItem struct {
	ID         uint      `gorm:"column:id;primaryKey" json:"id"`
	OrderID    uint      `json:"order_id"`
	MenuItemID uint      `json:"menu_item_id" binding:"required"`
	Quantity   int       `json:"quantity" binding:"required"`
	CreatedAt  time.Time `gorm:"column:created_at" json:"created_at"`
}
