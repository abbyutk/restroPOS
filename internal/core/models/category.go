package models

type Category struct {
	Id           string `json:"id"`
	RestaurantId string `json:"restaurant_id"`
	Name         string `json:"name"`
	SortOrder    int    `json:"sort_order"`
}
