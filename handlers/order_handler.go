package handlers

import (
	"food-delivery-backend/clients"
	"food-delivery-backend/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type OrderHandler struct {
	DB                 *gorm.DB
	NotificationClient *clients.NotificationClient
}

func NewOrderHandler(db *gorm.DB) *OrderHandler {
	return &OrderHandler{
		DB:                 db,
		NotificationClient: clients.NewNotificationClient(),
	}
}

func (h *OrderHandler) GetOrders(c *gin.Context) {
	var orders []models.Order
	h.DB.Preload("Items").Find(&orders)
	c.JSON(http.StatusOK, orders)
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var order models.Order
	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	order.Status = "created"
	if err := h.DB.Create(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "create failed"})
		return
	}

	if err := h.NotificationClient.SendOrderCreated(order); err != nil {
		c.JSON(http.StatusCreated, gin.H{
			"order":                order,
			"notification_warning": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, order)
}

func (h *OrderHandler) GetOrderByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var order models.Order
	if err := h.DB.Preload("Items").First(&order, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, order)
}
