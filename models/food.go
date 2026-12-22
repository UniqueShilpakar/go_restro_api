package models 

//defining the structure of a food object.
type Food struct {
	ID int `json:"id"`
	Name string `json:"name"`
	Price float64 `json:"price"`
	Category string `json:"category"`
}