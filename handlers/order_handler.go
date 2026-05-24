package handlers

import (
	"food-delivery-backend/clients"
	"food-delivery-backend/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type OrderHandler struct {
	DB                 *gorm.DB
	NotificationClient clients.OrderNotifier
}

func NewOrderHandler(db *gorm.DB) *OrderHandler {
	return NewOrderHandlerWithNotifier(db, clients.NewNotificationClient())
}

func NewOrderHandlerWithNotifier(db *gorm.DB, notifier clients.OrderNotifier) *OrderHandler {
	return &OrderHandler{
		DB:                 db,
		NotificationClient: notifier,
	}
}

type OrderStatusInput struct {
	Status string `json:"status" binding:"required,oneof=created accepted cooking delivering completed cancelled"`
}

func (h *OrderHandler) GetOrders(c *gin.Context) {
	var orders []models.Order
	if err := h.DB.Preload("Items").Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, orders)
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var order models.Order
	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if len(order.Items) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "order items are required"})
		return
	}

	for _, item := range order.Items {
		if item.Quantity <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "quantity must be greater than zero"})
			return
		}

		var menuItem models.MenuItem
		if err := h.DB.First(&menuItem, item.MenuItemID).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "menu item not found"})
			return
		}
	}

	order.Status = "created"
	if err := h.DB.Create(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if h.NotificationClient != nil {
		if err := h.NotificationClient.SendOrderCreated(order); err != nil {
			c.JSON(http.StatusCreated, gin.H{
				"order":                order,
				"notification_warning": err.Error(),
			})
			return
		}
	}

	c.JSON(http.StatusCreated, order)
}

func (h *OrderHandler) UpdateOrderStatus(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var input OrderStatusInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var order models.Order
	if err := h.DB.Preload("Items").First(&order, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	order.ID = id
	order.Status = input.Status
	if err := h.DB.Model(&models.Order{}).Where("id = ?", id).Update("status", input.Status).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if h.NotificationClient != nil {
		if err := h.NotificationClient.SendOrderCreated(order); err != nil {
			c.JSON(http.StatusOK, gin.H{
				"order":                order,
				"notification_warning": err.Error(),
			})
			return
		}
	}

	c.JSON(http.StatusOK, order)
}

func (h *OrderHandler) DeleteOrder(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	result := h.DB.Delete(&models.Order{}, id)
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

func (h *OrderHandler) GetOrderByID(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var order models.Order
	if err := h.DB.Preload("Items").First(&order, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, order)
}
