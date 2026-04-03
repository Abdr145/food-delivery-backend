package main

import (
	"log"

	"food-delivery-backend/config"
	"food-delivery-backend/models"
	"food-delivery-backend/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	db := config.ConnectDB()
	err := db.AutoMigrate(
		&models.Restaurant{},
		&models.MenuItem{},
		&models.Order{},
		&models.OrderItem{},
	)
	if err != nil {
		log.Fatal("Migration failed:", err)
	}

	log.Println("Database migrated successfully ✅")
	r := gin.Default()

	routes.SetupRoutes(r, db)
	r.Run(":8080")
}
