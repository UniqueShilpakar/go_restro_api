package handlers

import (
	"encoding/json"
	"net/http"
	"restro-backend/database"
	"restro-backend/models"
)

//GET AND POST categories
//=======================================================
func CategoryHandler(w http.ResponseWriter, r *http.Request){
	//GET All category
	//*****************************************************
	if r.Method == http.MethodGet && r.URL.Path == "/categories" {
		rows, err := database.DB.Query(
			"SELECT id, name, description FROM categories",
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to retreive category")
			return
		}
		defer rows.Close()

		
		var categories []models.Category 
		for rows.Next(){
			var category models.Category
			err := rows.Scan(
				&category.ID,
				&category.Name,
				&category.Description,
			)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "Failed to read category data")
				return
			}
			categories = append(categories, category)
		}
		if err := rows.Err(); err != nil {
			writeError(w, http.StatusInternalServerError, "error while reading category")
			return
		}
		writeJSON(w, http.StatusOK, models.ApiResponse{
			Success: true,
			Message: "category retrieved succesfully",
			Data: categories,
		})
		return
	}

	//Post : creting a new category 
	if r.Method == http.MethodPost && r.URL.Path == "/categories"{
		var category models.Category
		err := json.NewDecoder(r.Body).Decode(&category)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON")
			return
		}
		if category.Name == ""{
			writeError(w, http.StatusBadRequest, "category name is required")
			return
		}
		result, err := database.DB.Exec(
			"INSERT INTO categories (name, description) VALUES (?, ?)",
			category.Name,
			category.Description,
		)
	if err != nil {
			writeError(w, http.StatusConflict, "Category already exists or could not be created")
			return
		}

		id, err := result.LastInsertId()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to get category ID")
			return
		}

		category.ID = int(id)

		writeJSON(w, http.StatusCreated, models.ApiResponse{
			Success: true,
			Message: "Category created successfully",
			Data:    category,
		})
		return
	}

	writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
}