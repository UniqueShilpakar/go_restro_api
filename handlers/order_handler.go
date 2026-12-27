package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"restro-backend/database"
	"restro-backend/models"
	"strconv"
	"strings"
	"time"
)

// OrderHandler decides which function to execute.
//----------------------------------------------------------------
func OrderHandler(w http.ResponseWriter, r *http.Request) {

	if r.URL.Path != "/orders" && r.URL.Path != "/orders/" {
		if r.Method == http.MethodGet {
			getOrderByID(w, r)
			return
		}
	}

	switch r.Method {
	case http.MethodPost:
		createOrder(w, r)
	case http.MethodGet:
		getOrders(w, r)
	case http.MethodPatch:
    	updateOrderStatus(w, r)
    return
	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// createOrder handles POST /orders.
func createOrder(w http.ResponseWriter, r *http.Request) {

	// Receive order data
	var request models.CreateOrderRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	if len(request.Items) == 0 {
		writeError(w, http.StatusBadRequest, "Order must contain at least one item")
		return
	}

	// Start database transaction
	tx, err := database.DB.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to start transaction")
		return
	}

	defer tx.Rollback()

	// Create main order
	result, err := tx.Exec(
		"INSERT INTO orders (total_amount, status) VALUES (?, ?)",
		0,
		"pending",
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to create order")
		return
	}

	orderID, err := result.LastInsertId()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to get order ID")
		return
	}

	var totalAmount float64
	var orderItems []models.OrderItem

	// Process each food item
	for _, item := range request.Items {

		if item.FoodID <= 0 || item.Quantity <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid food ID or quantity")
			return
		}

		// Retrieve actual food details from SQLite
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

		// Calculate subtotal
		subtotal := food.Price * float64(item.Quantity)
		totalAmount += subtotal

		// Save order item
		itemResult, err := tx.Exec(
			`INSERT INTO order_items
			(order_id, food_id, quantity, price)
			VALUES (?, ?, ?, ?)`,
			orderID,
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
			OrderID:  int(orderID),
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
		orderID,
	)

	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update order total")
		return
	}

	// Retrieve creation timestamp
	var createdAt string

	err = tx.QueryRow(
		"SELECT created_at FROM orders WHERE id = ?",
		orderID,
	).Scan(&createdAt)

	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to retrieve order date")
		return
	}

	parsedTime, err := time.Parse(time.RFC3339, createdAt)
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
		ID:          int(orderID),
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

// getOrders handles GET /orders.
func getOrders(w http.ResponseWriter, r *http.Request){
	//retrieve all orders
	rows, err := database.DB.Query(`
	SELECT id, total_amount, status, created_at
		FROM orders
		ORDER BY id DESC
	`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to retrieve order")
		return
	}
	defer rows.Close()
	var orders []models.Order

	//loop through each orders
	for rows.Next() {
		var order models.Order
		var createdAt string
		err := rows.Scan(
			&order.ID,
			&order.TotalAmount,
			&order.Status,
			&createdAt,
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to read orders")
			return
		}
		// converting sqlite timestamp into go time
		order.CreatedAt, err = time.Parse(time.RFC3339, createdAt)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to parse order data")
			return
		}
		//retrieve item velogining to this order
		itemRows, err := database.DB.Query(`
		SELECT 
				order_items.id,
				order_items.order_id,
				order_items.food_id,
				foods.name,
				order_items.quantity,
				order_items.price
			FROM order_items
			JOIN foods ON foods.id = order_items.food_id
			WHERE order_items.order_id = ?
		`, order.ID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to retreive order items")
			return
		}

	order.Items = []models.OrderItem{}

		for itemRows.Next() {

			var item models.OrderItem

			err := itemRows.Scan(
				&item.ID,
				&item.OrderID,
				&item.FoodID,
				&item.FoodName,
				&item.Quantity,
				&item.Price,
			)

			if err != nil {
				itemRows.Close()
				writeError(w, http.StatusInternalServerError, "Failed to read order items")
				return
			}

			item.Subtotal = item.Price * float64(item.Quantity)

			order.Items = append(order.Items, item)
		}

		if err := itemRows.Err(); err != nil {
			itemRows.Close()
			writeError(w, http.StatusInternalServerError, "Failed to read order items")
			return
		}

		itemRows.Close()

		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to read orders")
		return
	}

	writeJSON(w, http.StatusOK, models.ApiResponse{
		Success: true,
		Message: "Orders retrieved successfully",
		Data:    orders,
	})
}

	//Get order  by id
	func getOrderByID(w http.ResponseWriter, r *http.Request) {

		//extract order id from url
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) != 3 || parts[1] != "orders"{
			writeError(w, http.StatusBadRequest, "Invalid order URL")
			return
		}
		orderID, err := strconv.Atoi(parts[2])
		if err != nil || orderID <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid order ID")
			return
		}

		//retrieveing order details
		var order models.Order
		var createdAt string

		err = database.DB.QueryRow(`
		SELECT id, total_amount, status, created_at
		FROM orders
		WHERE id = ?
	`, orderID).Scan(
		&order.ID,
		&order.TotalAmount,
		&order.Status,
		&createdAt,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to retreive order")
		return
	}
	order.CreatedAt, err = time.Parse(time.RFC3339, createdAt)

	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to parse order date")
		return
	}

// Retrieve order items
	rows, err := database.DB.Query(`
		SELECT
			order_items.id,
			order_items.order_id,
			order_items.food_id,
			foods.name,
			order_items.quantity,
			order_items.price
		FROM order_items
		JOIN foods ON foods.id = order_items.food_id
		WHERE order_items.order_id = ?
	`, orderID)

	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to retrieve order items")
		return
	}
	defer rows.Close()

	order.Items = []models.OrderItem{}

	for rows.Next() {

		var item models.OrderItem

		err := rows.Scan(
			&item.ID,
			&item.OrderID,
			&item.FoodID,
			&item.FoodName,
			&item.Quantity,
			&item.Price,
		)

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to read order items")
			return
		}

		item.Subtotal = item.Price * float64(item.Quantity)

		order.Items = append(order.Items, item)
	}

	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to read order items")
		return
	}

	writeJSON(w, http.StatusOK, models.ApiResponse{
		Success: true,
		Message: "Order retrieved successfully",
		Data: order,
	})
	}
	//PATCH method

func updateOrderStatus(w http.ResponseWriter, r *http.Request) {

	// Extract order ID from URL
	parts := strings.Split(r.URL.Path, "/")

	if len(parts) != 3 || parts[1] != "orders" {
		writeError(w, http.StatusBadRequest, "Invalid order URL")
		return
	}

	orderID, err := strconv.Atoi(parts[2])

	if err != nil || orderID <= 0 {
		writeError(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	// Receive new status
	var request struct {
		Status string `json:"status"`
	}

	err = json.NewDecoder(r.Body).Decode(&request)

	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	// Validate status
	validStatuses := map[string]bool{
		"pending":   true,
		"preparing": true,
		"ready":     true,
		"completed": true,
		"cancelled": true,
	}

	if !validStatuses[request.Status] {
		writeError(w, http.StatusBadRequest, "Invalid order status")
		return
	}

	// Update order status
	result, err := database.DB.Exec(
		"UPDATE orders SET status = ? WHERE id = ?",
		request.Status,
		orderID,
	)

	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update order status")
		return
	}

	// Check whether order exists
	affected, err := result.RowsAffected()

	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to check updated order")
		return
	}

	if affected == 0 {
		writeError(w, http.StatusNotFound, "Order not found")
		return
	}

	// Return updated order
	var order models.Order
	var createdAt string

	err = database.DB.QueryRow(`
		SELECT id, total_amount, status, created_at
		FROM orders
		WHERE id = ?
	`, orderID).Scan(
		&order.ID,
		&order.TotalAmount,
		&order.Status,
		&createdAt,
	)

	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to retrieve updated order")
		return
	}

	order.CreatedAt, err = time.Parse(time.RFC3339, createdAt)

	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to parse order date")
		return
	}

	writeJSON(w, http.StatusOK, models.ApiResponse{
		Success: true,
		Message: "Order status updated successfully",
		Data:    order,
	})
}
