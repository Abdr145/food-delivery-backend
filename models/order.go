package models

import "gorm.io/gorm"

type Order struct {
	gorm.Model
	UserName string      `json:"user_name" binding:"required"`
	Status   string      `json:"status"`
	Items    []OrderItem `json:"items"`
}
