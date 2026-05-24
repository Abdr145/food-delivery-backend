package handlers

import (
	"net/http"

	"food-delivery-backend/clients"

	"github.com/gin-gonic/gin"
)

type NotificationHandler struct {
	Client clients.OrderNotifier
}

func NewNotificationHandler(client clients.OrderNotifier) *NotificationHandler {
	return &NotificationHandler{Client: client}
}

func (h *NotificationHandler) Health(c *gin.Context) {
	if h.Client == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
		return
	}

	if err := h.Client.CheckHealth(); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "unavailable",
			"error":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
