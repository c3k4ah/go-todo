package main

import (
	"log"

	"github.com/c3k4ah/go-todo/pkg/config"
	"github.com/c3k4ah/go-todo/pkg/models"
	"github.com/c3k4ah/go-todo/pkg/routes"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load("../../.env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	config.ConnectDatabase()
	db := config.GetDB()
	models.Init(db)

	router := gin.Default()

	// Set up the todo routes
	api := router.Group("/api")
	routes.TodoRoutes(api)

	router.Run(":8080")
}
