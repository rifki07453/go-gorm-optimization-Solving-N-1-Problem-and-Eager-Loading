package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go-gorm-optimization/config"
	"go-gorm-optimization/models"
)

func SeedData(w http.ResponseWriter, r *http.Request) {
	db := config.DB

	db.Exec("DELETE FROM posts")
	db.Exec("DELETE FROM users")

	// Generate 10000 Users
	const totalUsers = 10000
	const batchSize = 100 // Safe batch size for SQLite

	var users []models.User
	for i := 1; i <= totalUsers; i++ {
		users = append(users, models.User{Name: fmt.Sprintf("User %d", i)})
	}

	// Bulk Insert Users
	if err := db.CreateInBatches(&users, batchSize).Error; err != nil {
		http.Error(w, "Failed to seed users: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Generate Posts for all users
	var posts []models.Post
	for _, user := range users {
		posts = append(posts, models.Post{Title: fmt.Sprintf("Post A from %s", user.Name), UserID: user.ID})
		posts = append(posts, models.Post{Title: fmt.Sprintf("Post B from %s", user.Name), UserID: user.ID})
	}

	// Bulk Insert Posts
	if err := db.CreateInBatches(&posts, batchSize).Error; err != nil {
		http.Error(w, "Failed to seed posts: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Write([]byte(fmt.Sprintf("Seeded %d users and %d posts successfully!", len(users), len(posts))))
}

func GetNPlusOne(w http.ResponseWriter, r *http.Request) {
	fmt.Println("\n--- N+1 DEMO REQUEST ---")
	start := time.Now() // START TIMER

	var users []models.User
	config.DB.Find(&users)

	// Simulate N+1
	response := []map[string]interface{}{}
	for _, user := range users {
		var posts []models.Post
		config.DB.Model(&user).Association("Posts").Find(&posts)

		response = append(response, map[string]interface{}{
			"user":        user.Name,
			"posts_count": len(posts),
		})
	}

	duration := time.Since(start) // STOP TIMER
	fmt.Printf("\n[TIMER] Total Execution Time (N+1): %s\n", duration)

	json.NewEncoder(w).Encode(response)
}

func GetOptimized(w http.ResponseWriter, r *http.Request) {
	fmt.Println("\n--- OPTIMIZED REQUEST ---")
	start := time.Now() // START TIMER

	var users []models.User
	config.DB.Preload("Posts").Find(&users)

	response := []map[string]interface{}{}
	for _, user := range users {
		response = append(response, map[string]interface{}{
			"user":        user.Name,
			"posts_count": len(user.Posts),
		})
	}

	duration := time.Since(start) // STOP TIMER
	fmt.Printf("\n[TIMER] Total Execution Time (Optimized): %s\n", duration)

	json.NewEncoder(w).Encode(response)
}

func GetRawJSON(w http.ResponseWriter, r *http.Request) {
	// Demonstrasi User struct langsung ke JSON
	var users []models.User
	// Limit 5 aja biar gak kepanjangan outputnya
	config.DB.Limit(5).Preload("Posts").Find(&users)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}
