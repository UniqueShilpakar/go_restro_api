
package main

import (
	"fmt"
	"net/http"

	"restro-backend/database"
	"restro-backend/handlers"
	"restro-backend/middleware"
)

func main() {

	// Connect to SQLite
	database.ConnectDB()

	// Public routes (JWT not required)
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Restaurant backend is running")
	})

	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/login", handlers.LoginHandler)

	// Protected Food routes
	http.Handle("/foods", middleware.AuthMiddleware(
		http.HandlerFunc(handlers.FoodHandler),
	))
	http.Handle("/foods/", middleware.AuthMiddleware(
		http.HandlerFunc(handlers.FoodHandler),
	))

	// Protected Category routes
	http.Handle("/categories", middleware.AuthMiddleware(
		http.HandlerFunc(handlers.CategoryHandler),
	))
	http.Handle("/categories/", middleware.AuthMiddleware(
		http.HandlerFunc(handlers.CategoryHandler),
	))

	// Protected Order routes
	http.Handle("/orders", middleware.AuthMiddleware(
		http.HandlerFunc(handlers.OrderHandler),
	))
	http.Handle("/orders/", middleware.AuthMiddleware(
		http.HandlerFunc(handlers.OrderHandler),
	))

	// Protected Table routes
	http.Handle("/tables", middleware.AuthMiddleware(
		http.HandlerFunc(handlers.TableHandler),
	))
	http.Handle("/tables/", middleware.AuthMiddleware(
		http.HandlerFunc(handlers.TableHandler),
	))

	fmt.Println("Server is running at http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server error:", err)
	}
}
