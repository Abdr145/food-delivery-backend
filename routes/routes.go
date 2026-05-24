package routes

import (
	"net/http"

	"food-delivery-backend/clients"
	"food-delivery-backend/handlers"
	"food-delivery-backend/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(r *gin.Engine, db *gorm.DB) {
	authHandler := handlers.NewAuthHandler(db)
	restaurantHandler := handlers.NewRestaurantHandler(db)
	menuHandler := handlers.NewMenuItemHandler(db)
	notificationClient := clients.NewNotificationClient()
	notificationHandler := handlers.NewNotificationHandler(notificationClient)
	orderHandler := handlers.NewOrderHandlerWithNotifier(db, notificationClient)

	api := r.Group("/api")
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})
		api.GET("/notifications/health", notificationHandler.Health)

		api.POST("/register", authHandler.Register)
		api.POST("/login", authHandler.Login)

		api.GET("/restaurants", restaurantHandler.GetRestaurants)
		api.GET("/restaurants/:id", restaurantHandler.GetRestaurantByID)
		api.GET("/restaurants/:id/menu-items", restaurantHandler.GetRestaurantMenuItems)

		api.GET("/menu-items", menuHandler.GetMenuItems)
		api.GET("/menu-items/:id", menuHandler.GetMenuItemByID)

		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware())
		{
			protected.GET("/profile", authHandler.Profile)
			protected.POST("/orders", orderHandler.CreateOrder)

			admin := protected.Group("/")
			admin.Use(middleware.RequireRole("admin"))
			{
				admin.POST("/users/update-role", authHandler.UpdateUserRole)
				admin.GET("/orders", orderHandler.GetOrders)
				admin.GET("/orders/:id", orderHandler.GetOrderByID)

				admin.POST("/restaurants", restaurantHandler.CreateRestaurant)
				admin.PUT("/restaurants/:id", restaurantHandler.UpdateRestaurant)
				admin.DELETE("/restaurants/:id", restaurantHandler.DeleteRestaurant)

				admin.POST("/menu-items", menuHandler.CreateMenuItem)
				admin.PUT("/menu-items/:id", menuHandler.UpdateMenuItem)
				admin.DELETE("/menu-items/:id", menuHandler.DeleteMenuItem)

				admin.PUT("/orders/:id/status", orderHandler.UpdateOrderStatus)
				admin.DELETE("/orders/:id", orderHandler.DeleteOrder)
			}
		}
	}
}
