package models 

//defining the structure of a food object.
type Food struct {
	ID int `json:"id"`
	Name string `json:"name"`
	Price float64 `json:"price"`
	Category string `json:"category"`
}

//used for partial updates (PATCH)
//PATCH needs to distinguish between a field that was not sent (nil) 
// and a field that was sent with a zero value.
type UpdateFood struct {
	Name *string `json:"name"`
	Price *float64 `json:"price"`
	Category *string `json:"category"`
}
