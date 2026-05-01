package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

type OrderNotificationRequest struct {
	OrderID    uint   `json:"order_id" binding:"required"`
	UserName   string `json:"user_name"`
	Status     string `json:"status"`
	ItemsCount int    `json:"items_count"`
}

func main() {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.POST("/notify", func(c *gin.Context) {
		var input OrderNotificationRequest
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		log.Printf("order notification received: order_id=%d user_name=%s status=%s items_count=%d",
			input.OrderID,
			input.UserName,
			input.Status,
			input.ItemsCount,
		)

		c.JSON(http.StatusOK, gin.H{"message": "notification accepted"})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	log.Printf("notification service listening on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
