package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"restro-backend/database"
	"restro-backend/models"
	"strconv"
	"strings"
)

// GET AND POST categories
// =======================================================
func CategoryHandler(w http.ResponseWriter, r *http.Request) {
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
		for rows.Next() {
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
			Data:    categories,
		})
		return
	}

	// GET: Retrieve category by ID
	//------------------------------------------------------------------------

	if r.Method == http.MethodGet && r.URL.Path != "/categories" {
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) != 3 || parts[1] != "categories" {
			writeError(w, http.StatusBadRequest, "Invalid Url")
			return
		}
		id, err := strconv.Atoi(parts[2])
		if err != nil || id <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid category id")
			return
		}
		var category models.Category

		err = database.DB.QueryRow(
			"SELECT id, name, description FROM categories WHERE id = ?",
			id,
		).Scan(
			&category.ID,
			&category.Name,
			&category.Description,
		)
		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "Category not found")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to retreive category")
			return
		}
		writeJSON(w, http.StatusOK, models.ApiResponse{
			Success: true,
			Message: "Category retrieved successfully",
			Data:    category,
		})
		return
	}

	//Post : creting a new category
	//-----------------------------------------------------------------------
	if r.Method == http.MethodPost && r.URL.Path == "/categories" {
		var category models.Category
		err := json.NewDecoder(r.Body).Decode(&category)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON")
			return
		}
		if category.Name == "" {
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

	// PUT: Update entire category
	//=========================================================================
	if r.Method == http.MethodPut {

		parts := strings.Split(r.URL.Path, "/")

		if len(parts) != 3 || parts[1] != "categories" {
			writeError(w, http.StatusBadRequest, "Invalid URL")
			return
		}

		id, err := strconv.Atoi(parts[2])
		if err != nil || id <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid category ID")
			return
		}

		var category models.Category

		err = json.NewDecoder(r.Body).Decode(&category)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON")
			return
		}

		if category.Name == "" {
			writeError(w, http.StatusBadRequest, "Category name is required")
			return
		}

		result, err := database.DB.Exec(
			`UPDATE categories
			 SET name = ?, description = ?
			 WHERE id = ?`,
			category.Name,
			category.Description,
			id,
		)

		if err != nil {
			writeError(w, http.StatusConflict, "Category already exists or update failed")
			return
		}

		affected, err := result.RowsAffected()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to check update")
			return
		}

		if affected == 0 {
			writeError(w, http.StatusNotFound, "Category not found")
			return
		}

		category.ID = id

		writeJSON(w, http.StatusOK, models.ApiResponse{
			Success: true,
			Message: "Category updated successfully",
			Data:    category,
		})
		return
	}

	// PATCH: Partially update category
	//=========================================================================
	if r.Method == http.MethodPatch {

		parts := strings.Split(r.URL.Path, "/")

		if len(parts) != 3 || parts[1] != "categories" {
			writeError(w, http.StatusBadRequest, "Invalid URL")
			return
		}

		id, err := strconv.Atoi(parts[2])
		if err != nil || id <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid category ID")
			return
		}

		var update struct {
			Name        *string `json:"name"`
			Description *string `json:"description"`
		}

		err = json.NewDecoder(r.Body).Decode(&update)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON")
			return
		}

		var category models.Category

		err = database.DB.QueryRow(
			"SELECT id, name, description FROM categories WHERE id = ?",
			id,
		).Scan(
			&category.ID,
			&category.Name,
			&category.Description,
		)

		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "Category not found")
			return
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to retrieve category")
			return
		}

		if update.Name != nil {
			if *update.Name == "" {
				writeError(w, http.StatusBadRequest, "Category name cannot be empty")
				return
			}
			category.Name = *update.Name
		}

		if update.Description != nil {
			category.Description = *update.Description
		}

		_, err = database.DB.Exec(
			`UPDATE categories
			 SET name = ?, description = ?
			 WHERE id = ?`,
			category.Name,
			category.Description,
			id,
		)

		if err != nil {
			writeError(w, http.StatusConflict, "Category update failed")
			return
		}

		writeJSON(w, http.StatusOK, models.ApiResponse{
			Success: true,
			Message: "Category partially updated successfully",
			Data:    category,
		})
		return
	}

	writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
}
