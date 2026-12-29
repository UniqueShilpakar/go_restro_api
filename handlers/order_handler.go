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
func OrderHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/orders" && r.URL.Path != "/orders/" {
		if r.Method == http.MethodGet {
			getOrderByID(w, r)
			return
		}

		if r.Method == http.MethodPatch {
			updateOrderStatus(w, r)
			return
		}

		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	switch r.Method {
	case http.MethodPost:
		createOrder(w, r)

	case http.MethodGet:
		getOrders(w, r)

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// POST /orders
func createOrder(w http.ResponseWriter, r *http.Request) {
	var request models.CreateOrderRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	if request.TableID <= 0 {
		writeError(w, http.StatusBadRequest, "Valid table ID is required")
		return
	}

	if len(request.Items) == 0 {
		writeError(w, http.StatusBadRequest, "Order must contain at least one item")
		return
	}

	// Start transaction
	tx, err := database.DB.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to start transaction")
		return
	}
	defer tx.Rollback()

	// Check table availability
	var tableStatus string

	err = tx.QueryRow(
		"SELECT status FROM restaurant_tables WHERE id = ?",
		request.TableID,
	).Scan(&tableStatus)

	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "Restaurant table not found")
		return
	}

	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to retrieve table")
		return
	}

	if tableStatus != "available" {
		writeError(w, http.StatusConflict, "Table is not available")
		return
	}

	// Create order
	result, err := tx.Exec(`
		INSERT INTO orders (table_id, total_amount, status)
		VALUES (?, ?, ?)
	`, request.TableID, 0, "pending")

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

	// Process order items
	for _, item := range request.Items {
		if item.FoodID <= 0 || item.Quantity <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid food ID or quantity")
			return
		}

		var food models.Food

		err = tx.QueryRow(`
			SELECT id, name, price
			FROM foods
			WHERE id = ?
		`, item.FoodID).Scan(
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

		subtotal := food.Price * float64(item.Quantity)
		totalAmount += subtotal

		itemResult, err := tx.Exec(`
			INSERT INTO order_items
			(order_id, food_id, quantity, price)
			VALUES (?, ?, ?, ?)
		`, orderID, food.ID, item.Quantity, food.Price)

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

	// Update order total
	_, err = tx.Exec(
		"UPDATE orders SET total_amount = ? WHERE id = ?",
		totalAmount,
		orderID,
	)

	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update order total")
		return
	}

	// Get creation date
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

	// Mark table as occupied
	_, err = tx.Exec(
		"UPDATE restaurant_tables SET status = ? WHERE id = ?",
		"occupied",
		request.TableID,
	)

	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update table status")
		return
	}

	// Save all changes
	err = tx.Commit()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to save order")
		return
	}

	tableID := request.TableID

	order := models.Order{
		ID:          int(orderID),
		TableID:     &tableID,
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

// getOrderItems retrieves all items belonging to an order.
func getOrderItems(orderID int) ([]models.OrderItem, error) {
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
		return nil, err
	}
	defer rows.Close()

	items := []models.OrderItem{}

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
			return nil, err
		}

		item.Subtotal = item.Price * float64(item.Quantity)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

// GET /orders
func getOrders(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(`
		SELECT id, table_id, total_amount, status, created_at
		FROM orders
		ORDER BY id DESC
	`)

	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to retrieve orders")
		return
	}
	defer rows.Close()

	var orders []models.Order

	for rows.Next() {
		var order models.Order
		var tableID sql.NullInt64
		var createdAt string

		err := rows.Scan(
			&order.ID,
			&tableID,
			&order.TotalAmount,
			&order.Status,
			&createdAt,
		)

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to read orders")
			return
		}

		if tableID.Valid {
			id := int(tableID.Int64)
			order.TableID = &id
		}

		order.CreatedAt, err = time.Parse(time.RFC3339, createdAt)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to parse order date")
			return
		}

		order.Items, err = getOrderItems(order.ID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to retrieve order items")
			return
		}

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

// GET /orders/{id}
func getOrderByID(w http.ResponseWriter, r *http.Request) {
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

	var order models.Order
	var tableID sql.NullInt64
	var createdAt string

	err = database.DB.QueryRow(`
		SELECT id, table_id, total_amount, status, created_at
		FROM orders
		WHERE id = ?
	`, orderID).Scan(
		&order.ID,
		&tableID,
		&order.TotalAmount,
		&order.Status,
		&createdAt,
	)

	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "Order not found")
		return
	}

	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to retrieve order")
		return
	}

	if tableID.Valid {
		id := int(tableID.Int64)
		order.TableID = &id
	}

	order.CreatedAt, err = time.Parse(time.RFC3339, createdAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to parse order date")
		return
	}

	order.Items, err = getOrderItems(orderID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to retrieve order items")
		return
	}

	writeJSON(w, http.StatusOK, models.ApiResponse{
		Success: true,
		Message: "Order retrieved successfully",
		Data:    order,
	})
}

// PATCH /orders/{id}
func updateOrderStatus(w http.ResponseWriter, r *http.Request) {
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

	var request struct {
		Status string `json:"status"`
	}

	err = json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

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

	// Start transaction
	tx, err := database.DB.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to start transaction")
		return
	}
	defer tx.Rollback()

	// Get table ID for this order
	var tableID sql.NullInt64

	err = tx.QueryRow(
		"SELECT table_id FROM orders WHERE id = ?",
		orderID,
	).Scan(&tableID)

	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "Order not found")
		return
	}

	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to retrieve order")
		return
	}

	// Update order status
	_, err = tx.Exec(
		"UPDATE orders SET status = ? WHERE id = ?",
		request.Status,
		orderID,
	)

	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update order status")
		return
	}

	// Update related table status
	if tableID.Valid {
		newTableStatus := "occupied"

		if request.Status == "completed" || request.Status == "cancelled" {
			newTableStatus = "available"
		}

		_, err = tx.Exec(
			"UPDATE restaurant_tables SET status = ? WHERE id = ?",
			newTableStatus,
			tableID.Int64,
		)

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to update table status")
			return
		}
	}

	// Retrieve updated order
	var order models.Order
	var createdAt string

	err = tx.QueryRow(`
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

	if tableID.Valid {
		id := int(tableID.Int64)
		order.TableID = &id
	}

	order.CreatedAt, err = time.Parse(time.RFC3339, createdAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to parse order date")
		return
	}

	order.Items, err = getOrderItems(orderID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to retrieve order items")
		return
	}

	// Commit transaction
	err = tx.Commit()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to save order changes")
		return
	}

	writeJSON(w, http.StatusOK, models.ApiResponse{
		Success: true,
		Message: "Order status updated successfully",
		Data:    order,
	})
}
