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

type MenuItemInput struct {
	Name         string  `json:"name" binding:"required"`
	Price        float64 `json:"price" binding:"required,gt=0"`
	RestaurantID uint    `json:"restaurant_id" binding:"required"`
}

func NewMenuItemHandler(db *gorm.DB) *MenuItemHandler {
	return &MenuItemHandler{DB: db}
}

func (h *MenuItemHandler) GetMenuItems(c *gin.Context) {
	var items []models.MenuItem
	if err := h.DB.Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *MenuItemHandler) GetMenuItemByID(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var item models.MenuItem
	if err := h.DB.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *MenuItemHandler) CreateMenuItem(c *gin.Context) {
	var input MenuItemInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var restaurant models.Restaurant
	if err := h.DB.First(&restaurant, input.RestaurantID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "restaurant not found"})
		return
	}

	item := models.MenuItem{
		Name:         input.Name,
		Price:        input.Price,
		RestaurantID: input.RestaurantID,
	}

	if err := h.DB.Create(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *MenuItemHandler) UpdateMenuItem(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var item models.MenuItem
	if err := h.DB.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	var input MenuItemInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var restaurant models.Restaurant
	if err := h.DB.First(&restaurant, input.RestaurantID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "restaurant not found"})
		return
	}

	if err := h.DB.Model(&item).Updates(models.MenuItem{
		Name:         input.Name,
		Price:        input.Price,
		RestaurantID: input.RestaurantID,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *MenuItemHandler) DeleteMenuItem(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	result := h.DB.Delete(&models.MenuItem{}, id)
	if result.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "delete failed"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
