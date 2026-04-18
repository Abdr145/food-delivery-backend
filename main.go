package main

import (
	"food-delivery-backend/config"
	"food-delivery-backend/routes"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	db := config.ConnectDB()
	log.Println("Database connected")
	r := gin.Default()
	routes.SetupRoutes(r, db)
	r.Run(":8080")
}
