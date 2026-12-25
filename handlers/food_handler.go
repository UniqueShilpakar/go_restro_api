package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	//"net/url"
	"restro-backend/database"
	"restro-backend/models"
	"strconv"
	"strings"
)

var foods []models.Food

// Reuseable JSON response function
func writeJSON(w http.ResponseWriter, statusCode int, response models.ApiResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}

// reuseable error response
func writeError(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, models.ApiResponse{
		Success: false,
		Message: message,
	})
}

// main food handler
// -----------------------------------------------------------------
func FoodHandler(w http.ResponseWriter, r *http.Request) {

	// GET: Retrieve all foods
	//====================================================================
	if r.Method == http.MethodGet && r.URL.Path == "/foods" {

		rows, err := database.DB.Query(
			"SELECT id, name, price, category FROM foods",
		)

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to retrieve foods")
			return
		}
		defer rows.Close()

		var foods []models.Food

		for rows.Next() {
			var food models.Food

			err := rows.Scan(
				&food.ID,
				&food.Name,
				&food.Price,
				&food.Category,
			)

			if err != nil {
				writeError(w, http.StatusInternalServerError, "Failed to read food data")
				return
			}

			foods = append(foods, food)
		}

		// Check for errors encountered during row iteration
		if err := rows.Err(); err != nil {
			writeError(w, http.StatusInternalServerError, "Error while reading foods")
			return
		}

		writeJSON(w, http.StatusOK, models.ApiResponse{
			Success: true,
			Message: "Foods retrieved successfully",
			Data:    foods,
		})
		return
	}

	//GET: Retrieve food by id
	//==============================================================================

	if r.Method == http.MethodGet && r.URL.Path != "/foods" {
		parts := strings.Split(r.URL.Path, "/")

		if len(parts) != 3 || parts[1] != "foods" {
			writeError(w, http.StatusBadRequest, "invalid url")
			return
		}
		id, err := strconv.Atoi(parts[2])

		if err != nil || id <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid food ID")
			return
		}
		var food models.Food

		err = database.DB.QueryRow(
			"SELECT id, name, price, category FROM foods WHERE id = ?",
			id,
		).Scan(
			&food.ID,
			&food.Name,
			&food.Price,
			&food.Category,
		)
		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "Food not found")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to retrieve food")
			return
		}

		writeJSON(w, http.StatusOK, models.ApiResponse{
			Success: true,
			Message: "Food retrieved successfully",
			Data:    food,
		})
		return
	}
	// POST: Create new food
	//***************************************************************************
	if r.Method == http.MethodPost && r.URL.Path == "/foods" {

		var food models.Food

		err := json.NewDecoder(r.Body).Decode(&food)

		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON")
			return
		}
		if food.Name == "" || food.Price <= 0 || food.Category == "" {
			writeError(w, http.StatusBadRequest, "Invalid Food details")
			return
		}
		result, err := database.DB.Exec(
			"INSERT INTO foods (name, price, category) VALUES (?, ?, ?)",
			food.Name,
			food.Price,
			food.Category,
		)

		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to create food")
			return
		}
		id, err := result.LastInsertId()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to get food ID")
			return
		}

		food.ID = int(id)

		writeJSON(w, http.StatusOK, models.ApiResponse{
			Success: true,
			Message: "food created succesfully",
			Data:    food,
		})
		return
	}

	//put method
	//*************************************************************
	if r.Method == http.MethodPut {
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) != 3 || parts[1] != "foods" {
			writeError(w, http.StatusBadRequest, "invalid url")
			return
		}
		id, err := strconv.Atoi(parts[2])
		if err != nil || id <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid food ID")
			return
		}
		var updatedFood models.Food
		err = json.NewDecoder(r.Body).Decode(&updatedFood)

		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON")
			return
		}
		if updatedFood.Name == "" ||
			updatedFood.Price <= 0 ||
			updatedFood.Category == "" {
			writeError(w, http.StatusBadRequest, "Invalid food details")
			return
		}

		result, err := database.DB.Exec(
			`UPDATE foods
         SET name = ?, price = ?, category = ?
         WHERE id = ?`,
			updatedFood.Name,
			updatedFood.Price,
			updatedFood.Category,
			id,
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to  updates foods")
			return
		}

		affected, err := result.RowsAffected()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to check updates")
			return
		}
		if affected == 0 {
			writeError(w, http.StatusNotFound, "Food not found")
			return
		}
		updatedFood.ID = id

		writeJSON(w, http.StatusOK, models.ApiResponse{
			Success: true,
			Message: "Food updated successfully",
			Data:    updatedFood,
		})
		return
	}

	//Patch handeling
	//***************************************************************

	if r.Method == http.MethodPatch {

		parts := strings.Split(r.URL.Path, "/")

		if len(parts) != 3 || parts[1] != "foods" {
			writeError(w, http.StatusBadRequest, "Invalid URL")
			return
		}

		id, err := strconv.Atoi(parts[2])
		if err != nil || id <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid food ID")
			return
		}

		var update models.UpdateFood

		err = json.NewDecoder(r.Body).Decode(&update)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON")
			return
		}

		// Get existing food
		var food models.Food

		err = database.DB.QueryRow(
			"SELECT id, name, price, category FROM foods WHERE id = ?",
			id,
		).Scan(
			&food.ID,
			&food.Name,
			&food.Price,
			&food.Category,
		)

		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "Food not found")
			return
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to retrieve food")
			return
		}

		// Update only supplied fields
		if update.Name != nil {
			if *update.Name == "" {
				writeError(w, http.StatusBadRequest, "Food name cannot be empty")
				return
			}
			food.Name = *update.Name
		}

		if update.Price != nil {
			if *update.Price <= 0 {
				writeError(w, http.StatusBadRequest, "Food price must be greater than zero")
				return
			}
			food.Price = *update.Price
		}

		if update.Category != nil {
			if *update.Category == "" {
				writeError(w, http.StatusBadRequest, "Food category cannot be empty")
				return
			}
			food.Category = *update.Category
		}

		// Save changes to SQLite
		_, err = database.DB.Exec(
			`UPDATE foods
         SET name = ?, price = ?, category = ?
         WHERE id = ?`,
			food.Name,
			food.Price,
			food.Category,
			id,
		)

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to update food")
			return
		}

		writeJSON(w, http.StatusOK, models.ApiResponse{
			Success: true,
			Message: "Food partially updated successfully",
			Data:    food,
		})
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}
