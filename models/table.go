package models

type ResturantTable struct {
	ID          int    `json:"id"`
	TableNumber int    `json:"table_number"`
	Capacity    int    `json:"capacity"`
	Status      string `json:"status"`
}
type UpdateTable struct {
    Capacity *int    `json:"capacity"`
    Status   *string `json:"status"`
}