package main

import (
	"food-delivery-backend/config"
	"food-delivery-backend/middleware"
	"food-delivery-backend/routes"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	db := config.ConnectDB()
	log.Println("Database connected")
	r := gin.Default()
	r.Use(middleware.CORSMiddleware())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/", func(c *gin.Context) {
		c.File("./frontend/index.html")
	})
	r.Static("/frontend", "./frontend")

	routes.SetupRoutes(r, db)
	r.Run(":8080")
}
