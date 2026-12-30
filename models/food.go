package models

// defining the structure of a food object.
type Food struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Category string  `json:"category"`
}

// used for partial updates (PATCH)
// PATCH needs to distinguish between a field that was not sent (nil)
// and a field that was sent with a zero value.
type UpdateFood struct {
	Name     *string  `json:"name"`
	Price    *float64 `json:"price"`
	Category *string  `json:"category"`
}

// Common API response structure
type ApiResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	//interface{}: allows Data to hold different types of values,
	//  such as a Food, a slice of Food, or other data.
}
