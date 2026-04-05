package main

import (
	"log"
	"thermal-printing-service/internal/api"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

func main() {
	// Initialize Viper for configuration management.
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("printer.type", "network")
	viper.SetDefault("printer.address", "localhost:9100")

	// Read from config file if available.
	viper.SetConfigFile("config.yaml")
	if err := viper.ReadInConfig(); err != nil {
		log.Printf("Warning: Config file not found. Using defaults.")
	}

	// Setup API handlers.
	handler := &api.PrintHandler{
		PrinterType: viper.GetString("printer.type"),
		Address:     viper.GetString("printer.address"),
	}

	// Setup Gin router.
	router := gin.Default()

	// API endpoints.
	v1 := router.Group("/v1")
	{
		v1.POST("/print", handler.Print)
		v1.GET("/health", handler.Health)
	}

	// Start the server.
	port := viper.GetString("server.port")
	log.Printf("Thermal Printing Service starting on port %s...", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
