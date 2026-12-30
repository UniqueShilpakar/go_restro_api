package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"restro-backend/database"
	"restro-backend/models"
	"restro-backend/utils"
	"strings"
)

// post register
// ------------------------------------------------------------------
func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	var request models.RegisterRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	//validating input
	request.Name = strings.TrimSpace(request.Name)
	request.Email = strings.TrimSpace(request.Email)

	if request.Name == "" || request.Email == "" || request.Password == "" {
		writeError(w, http.StatusBadRequest, "All fields are required")
		return
	}
	if len(request.Password) < 8 {
		writeError(w, http.StatusBadRequest, "Password must be at least 8 characters")
		return
	}

	//start db transaction
	tx, err := database.DB.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to start transaction")
		return
	}
	defer tx.Rollback()

	//allow only the first admin to register
	var userCount int
	err = tx.QueryRow("SELECT COUNT(*) FROM users").Scan(&userCount)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to check users")
		return
	}
	if userCount > 0 {
		writeError(w, http.StatusConflict, "Admin already registered")
		return
	}

	//Hash pw
	hashedPassword, err := utils.HashPassword(request.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	//save admin in database
	result, err := tx.Exec(`
		INSERT INTO users (name, email, password_hash, role)
		VALUES (?, ?, ?, ?)
	`, request.Name, request.Email, hashedPassword, "admin")

	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to register admin")
		return
	}
	userID, err := result.LastInsertId()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to retrieve user ID")
		return
	}

	err = tx.Commit()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to save admin")
		return
	}

	user := models.User{
		ID:    int(userID),
		Name:  request.Name,
		Email: request.Email,
		Role:  "admin",
	}

	writeJSON(w, http.StatusCreated, models.ApiResponse{
		Success: true,
		Message: "Admin registered successfully",
		Data:    user,
	})
}

func LoginHandler(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPost{
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	var request models.LoginRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	request.Email = strings.TrimSpace(request.Email)

	if request.Email == "" || request.Password  == ""{
		writeError(w, http.StatusBadRequest, "Email and password are required")
		return
	}

	var user models.User
	var hashedPassword string

	err = database.DB.QueryRow(`
		SELECT id, name, email, password_hash, role
		FROM users
		WHERE email = ?
	`, request.Email).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&hashedPassword,
		&user.Role,
	)
	if err == sql.ErrNoRows{//no matching records xa vane
		writeError(w, http.StatusUnauthorized, "Invalid email or password")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to retrieve user")
		return
	}
	err = utils.CheckPassword(hashedPassword, request.Password)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Invalid email or password")
		return
	}
	token, err := utils.GenerateToken(user.ID, user.Email, user.Role)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to generate token")
		return
	}
	writeJSON(w, http.StatusOK, models.ApiResponse{
		Success: true,
		Message: "Login successful",
		Data: map[string]interface{}{
			"user":  user,
			"token": token,
		},
	})
}
