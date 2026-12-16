package models

import "time"

type Dish struct {
	Id           string    `json:"id"`
	RestaurantId string    `json:"restaurant_id"`
	CategoryId   string    `json:"category_id"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	Price        float64   `json:"price"`
	ImageURL     string    `json:"image_url"`
	DietaryTags  []string  `json:"dietary_tags"`
	IsAvailable  bool      `json:"is_available"`
	CreatedBy    string    `json:"created_by"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
