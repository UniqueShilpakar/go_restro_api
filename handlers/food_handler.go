
package handlers

import (
    "encoding/json"
    "net/http"
    "restro-backend/models"
    "strconv"
    "strings"
)

var foods []models.Food

func FoodHandler(w http.ResponseWriter, r *http.Request) {

    // GET: Retrieve all foods
    if r.Method == http.MethodGet && r.URL.Path == "/foods" {

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(foods)
        return
    }

    // GET: Retrieve food by ID
    if r.Method == http.MethodGet && r.URL.Path != "/foods" {

        parts := strings.Split(r.URL.Path, "/")

        if len(parts) != 3 || parts[1] != "foods" {
            http.Error(w, "Invalid URL", http.StatusBadRequest)
            return
        }

        id, err := strconv.Atoi(parts[2])

        if err != nil || id <= 0 {
            http.Error(w, "Invalid food ID", http.StatusBadRequest)
            return
        }

        for _, food := range foods {

            if food.ID == id {

                w.Header().Set("Content-Type", "application/json")
                json.NewEncoder(w).Encode(food)
                return
            }
        }

        http.Error(w, "Food not found", http.StatusNotFound)
        return
    }

    // POST: Create new food
    if r.Method == http.MethodPost && r.URL.Path == "/foods" {

        var food models.Food

        err := json.NewDecoder(r.Body).Decode(&food)

        if err != nil {
            http.Error(w, "Invalid JSON", http.StatusBadRequest)
            return
        }

        if food.Name == "" || food.Price <= 0 {
            http.Error(w, "Invalid food details", http.StatusBadRequest)
            return
        }

        food.ID = len(foods) + 1
        foods = append(foods, food)

        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusCreated)
        json.NewEncoder(w).Encode(food)
        return
    }

    http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}
