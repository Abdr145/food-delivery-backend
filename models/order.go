package models

import "time"

type Order struct {
	ID        uint        `gorm:"column:id;primaryKey" json:"id"`
	UserName  string      `json:"user_name" binding:"required"`
	Status    string      `json:"status"`
	Items     []OrderItem `json:"items" gorm:"foreignKey:OrderID"`
	CreatedAt time.Time   `gorm:"column:created_at" json:"created_at"`
}
