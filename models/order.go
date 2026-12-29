package models

import "time"

// Order represents a restaurant order.
type Order struct {
	ID          int         `json:"id"`
	TotalAmount float64     `json:"total_amount"`
	Status      string      `json:"status"`
	CreatedAt   time.Time   `json:"created_at,omitempty"`
	Items       []OrderItem `json:"items,omitempty"`
	TableID     *int        `json:"table_id,omitempty"`
}

// OrderItem represents one food item inside an order.
type OrderItem struct {
	ID       int     `json:"id,omitempty"`
	OrderID  int     `json:"order_id,omitempty"`
	FoodID   int     `json:"food_id"`
	FoodName string  `json:"food_name,omitempty"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
	Subtotal float64 `json:"subtotal,omitempty"`
}

// CreateOrderRequest represents the JSON received from the API.
type CreateOrderRequest struct {
	Items   []OrderItem `json:"items"`
	TableID int         `json:"table_id"`
}

/*
Name	Purpose
Order	Main order structure
OrderItem	Individual food item
CreateOrderRequest	Incoming API request
Items	Field inside Order
orderItems	Local slice inside handler
*/
