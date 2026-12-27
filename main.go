package main

import (
	"fmt"
	"net/http"

	"restro-backend/database"
	"restro-backend/handlers"
)

func main() {

	// Connect to SQLite
	database.ConnectDB()

	// Health check
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Restaurant backend is running")
	})

	// Food routes
	http.HandleFunc("/foods", handlers.FoodHandler)
	http.HandleFunc("/foods/", handlers.FoodHandler)

	http.HandleFunc("/categories", handlers.CategoryHandler)
	http.HandleFunc("/categories/", handlers.CategoryHandler)

	// Order routes
	http.HandleFunc("/orders", handlers.OrderHandler)
	http.HandleFunc("/orders/", handlers.OrderHandler)

	http.HandleFunc("/tables", handlers.TableHandler)
	http.HandleFunc("/tables/", handlers.TableHandler)

	fmt.Println("Server is running at http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server error:", err)
	}
}
