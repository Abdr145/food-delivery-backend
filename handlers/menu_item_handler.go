package handlers

import (
	"net/http"

	"food-delivery-backend/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type MenuItemHandler struct {
	DB *gorm.DB
}

func NewMenuItemHandler(db *gorm.DB) *MenuItemHandler {
	return &MenuItemHandler{DB: db}
}

func (h *MenuItemHandler) GetMenuItems(c *gin.Context) {
	var items []models.MenuItem
	h.DB.Find(&items)
	c.JSON(http.StatusOK, items)
}

func (h *MenuItemHandler) CreateMenuItem(c *gin.Context) {
	var item models.MenuItem
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.DB.Create(&item)
	c.JSON(http.StatusCreated, item)
}
