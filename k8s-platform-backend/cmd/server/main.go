package main

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"k8s-platform/internal/handlers"
)

func main() {
	r := gin.Default()

	// Enable CORS for Angular development server
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:4200"},
		AllowMethods:     []string{"POST", "GET", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	api := r.Group("/api/v1")
	{
		api.POST("/apps", handlers.CreateApplication)
	}

	r.Run(":8080")
}