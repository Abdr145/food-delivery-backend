package clients

import (
	"fmt"
	"os"
	"time"

	"food-delivery-backend/models"

	"github.com/go-resty/resty/v2"
)

type NotificationClient struct {
	client  *resty.Client
	baseURL string
}

type OrderNotifier interface {
	SendOrderCreated(order models.Order) error
	CheckHealth() error
}

type OrderNotificationRequest struct {
	OrderID    uint   `json:"order_id"`
	UserName   string `json:"user_name"`
	Status     string `json:"status"`
	ItemsCount int    `json:"items_count"`
}

func NewNotificationClient() *NotificationClient {
	baseURL := os.Getenv("NOTIFICATION_SERVICE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8081"
	}

	client := resty.New().
		SetBaseURL(baseURL).
		SetTimeout(3 * time.Second).
		SetRetryCount(2).
		SetRetryWaitTime(500 * time.Millisecond)

	return &NotificationClient{
		client:  client,
		baseURL: baseURL,
	}
}

func (c *NotificationClient) SendOrderCreated(order models.Order) error {
	payload := OrderNotificationRequest{
		OrderID:    order.ID,
		UserName:   order.UserName,
		Status:     order.Status,
		ItemsCount: len(order.Items),
	}

	resp, err := c.client.R().
		SetHeader("Content-Type", "application/json").
		SetBody(payload).
		Post("/notify")
	if err != nil {
		return err
	}
	if resp.IsError() {
		return fmt.Errorf("notification service returned %s: %s", resp.Status(), resp.String())
	}

	return nil
}

func (c *NotificationClient) CheckHealth() error {
	resp, err := c.client.R().Get("/health")
	if err != nil {
		return err
	}
	if resp.IsError() {
		return fmt.Errorf("notification service returned %s: %s", resp.Status(), resp.String())
	}

	return nil
}
