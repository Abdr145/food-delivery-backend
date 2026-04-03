package routes

import (
	"food-delivery-backend/handlers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(r *gin.Engine, db *gorm.DB) {
	restaurant := handlers.NewRestaurantHandler(db)
	menu := handlers.NewMenuItemHandler(db)
	order := handlers.NewOrderHandler(db)

	api := r.Group("/api")
	{
		api.GET("/restaurants", restaurant.GetRestaurants)
		api.POST("/restaurants", restaurant.CreateRestaurant)
		api.GET("/restaurants/:id", restaurant.GetRestaurantByID)
		api.PUT("/restaurants/:id", restaurant.UpdateRestaurant)
		api.DELETE("/restaurants/:id", restaurant.DeleteRestaurant)

		api.GET("/menu-items", menu.GetMenuItems)
		api.POST("/menu-items", menu.CreateMenuItem)

		api.GET("/orders", order.GetOrders)
		api.POST("/orders", order.CreateOrder)
		api.GET("/orders/:id", order.GetOrderByID)
	}
}
