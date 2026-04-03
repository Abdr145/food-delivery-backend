package handlers

import (
	"net/http"
	"strconv"

	"food-delivery-backend/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type RestaurantHandler struct {
	DB *gorm.DB
}

func NewRestaurantHandler(db *gorm.DB) *RestaurantHandler {
	return &RestaurantHandler{DB: db}
}

func (h *RestaurantHandler) GetRestaurants(c *gin.Context) {
	var restaurants []models.Restaurant
	h.DB.Find(&restaurants)
	c.JSON(http.StatusOK, restaurants)
}

func (h *RestaurantHandler) CreateRestaurant(c *gin.Context) {
	var restaurant models.Restaurant

	if err := c.ShouldBindJSON(&restaurant); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.DB.Create(&restaurant)
	c.JSON(http.StatusCreated, restaurant)
}

func (h *RestaurantHandler) GetRestaurantByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var restaurant models.Restaurant
	if err := h.DB.First(&restaurant, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, restaurant)
}

func (h *RestaurantHandler) UpdateRestaurant(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var restaurant models.Restaurant
	if err := h.DB.First(&restaurant, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	var input models.Restaurant
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.DB.Model(&restaurant).Updates(input)
	c.JSON(http.StatusOK, restaurant)
}
func (h *RestaurantHandler) DeleteRestaurant(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.DB.Delete(&models.Restaurant{}, id).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "delete failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
