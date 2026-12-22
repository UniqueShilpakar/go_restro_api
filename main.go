package main

import (
	"fmt"
	"net/http"
	"restro-backend/handlers"
)
func main () {
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "resturnat backend is runnning")
	})

	//food routes
	http.HandleFunc("/foods", handlers.FoodHandler)
	http.HandleFunc("/foods/", handlers.FoodHandler)
	
	fmt.Println("server is running at http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("server error: ", err)
	}
}