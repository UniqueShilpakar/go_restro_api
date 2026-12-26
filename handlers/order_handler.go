package handlers

import (
	"time"
	"database/sql"
	"encoding/json"
	"net/http"
	"restro-backend/database"
	"restro-backend/models"
)
func OrderHandler(w http.ResponseWriter, r *http.Request){
	//Post method
	if r.Method !=  http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method is not allowed")
		return
	}
	//recieve order data 
	var request models.CreateOrderRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if  err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	if len(request.Items) == 0 {
		writeError(w, http.StatusBadRequest, "Order must contain at least one item")
		return
	}
	//start database transaction
	tx, err := database.DB.Begin() 
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to start transaction")
		return
	}
	//automatically rollbacks if somethings dails
	defer tx.Rollback()

	//creating the main order
	result, err := tx.Exec(
		"INSERT INTO orders (total_amount, status) VALUES (?, ?)",
		0,
		"pending",
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to create order")
		return
	}
	OrderID, err := result.LastInsertId() 
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to get order ID")
		return
	}
	var totalAmount float64
	var orderItems []models.OrderItem

	//process each food item
	for _, item := range request.Items{
		if item.FoodID <= 0 || item.Quantity <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid food id or quantity")
			return
		}
		//get actual foods details form sqlite
		var food models.Food
		err := tx.QueryRow(
			"SELECT id, name, price FROM foods WHERE id = ?",
			item.FoodID,
		).Scan(
			&food.ID,
			&food.Name,
			&food.Price,
		)
		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "Food not found")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to retrieve food")
			return
		}

		//calculate sub totals
		subtotal := food.Price * float64(item.Quantity)
		totalAmount += subtotal

		//save order item
		itemResult, err := tx.Exec(
				`INSERT INTO order_items
			 (order_id, food_id, quantity, price)
			 VALUES (?, ?, ?, ?)`,
			OrderID,
			food.ID,
			item.Quantity,
			food.Price,
		)

	if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to save order item")
			return
		}

		itemID, err := itemResult.LastInsertId()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to get order item ID")
			return
		}

		orderItems = append(orderItems, models.OrderItem{
			ID:       int(itemID),
			OrderID:  int(OrderID),
			FoodID:   food.ID,
			FoodName: food.Name,
			Quantity: item.Quantity,
			Price:    food.Price,
			Subtotal: subtotal,
		})
	}

	// Update final order amount
	_, err = tx.Exec(
		"UPDATE orders SET total_amount = ? WHERE id = ?",
		totalAmount,
		OrderID,
	)

	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update order total")
		return
	}

	// Retrieve creation timestamp
	var createdAt string

	err = tx.QueryRow(
		"SELECT created_at FROM orders WHERE id = ?",
		OrderID,
	).Scan(&createdAt)

	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to retrieve order date")
		return
	}

	parsedTime, err := time.Parse("2006-01-02 15:04:05", createdAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to parse order date")
		return
	}

	// Commit transaction
	err = tx.Commit()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to save order")
		return
	}

	// Prepare response
	order := models.Order{
		ID:          int(OrderID),
		TotalAmount: totalAmount,
		Status:      "pending",
		CreatedAt:   parsedTime,
		Items:       orderItems,
	}

	writeJSON(w, http.StatusCreated, models.ApiResponse{
		Success: true,
		Message: "Order created successfully",
		Data:    order,
	})
}