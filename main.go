package main

import (
	"go-gorm-optimization/config"
	"go-gorm-optimization/handlers"
	"go-gorm-optimization/models"
	"log"
	"net/http"
)

func main() {
	// 1. Connect DB
	config.ConnectDB()

	// 2. AutoMigrate
	config.DB.AutoMigrate(&models.User{}, &models.Post{})

	// 3. Setup Routes
	http.HandleFunc("/seed", handlers.SeedData)
	http.HandleFunc("/n-plus-one", handlers.GetNPlusOne) // Log: N+1 queries
	http.HandleFunc("/optimized", handlers.GetOptimized) // Log: 2 queries
	http.HandleFunc("/raw-json", handlers.GetRawJSON)    // Log: JSON Tags Demo

	// 4. Start Server
	log.Println("Server running on port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
