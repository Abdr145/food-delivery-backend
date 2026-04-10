package routes

import (
	"food-delivery-backend/handlers"
	"food-delivery-backend/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(r *gin.Engine, db *gorm.DB) {
	authHandler := handlers.NewAuthHandler(db)
	restaurantHandler := handlers.NewRestaurantHandler(db)
	menuHandler := handlers.NewMenuItemHandler(db)
	orderHandler := handlers.NewOrderHandler(db)

	api := r.Group("/api")
	{
		api.POST("/register", authHandler.Register)
		api.POST("/login", authHandler.Login)
		api.GET("/restaurants", restaurantHandler.GetRestaurants)
		api.GET("/restaurants/:id", restaurantHandler.GetRestaurantByID)
		api.GET("/menu-items", menuHandler.GetMenuItems)
		api.GET("/orders", orderHandler.GetOrders)
		api.GET("/orders/:id", orderHandler.GetOrderByID)
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware())
		{
			protected.POST("/restaurants", restaurantHandler.CreateRestaurant)
			protected.PUT("/restaurants/:id", restaurantHandler.UpdateRestaurant)
			protected.DELETE("/restaurants/:id", restaurantHandler.DeleteRestaurant)

			protected.POST("/menu-items", menuHandler.CreateMenuItem)

			protected.POST("/orders", orderHandler.CreateOrder)
		}
	}
}
