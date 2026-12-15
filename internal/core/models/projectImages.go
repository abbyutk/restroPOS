package models

import "time"
type ProjectImages struct {
	ProjectImagesID int64 `json:"pi_id"`
	PropertyID int64 `json:"pi_property_id"`
	ImageURL string `json:"pi_image_url"`
    ImageTitle string `json:"pi_image_title"`
	CreatedAt time.Time `json:"pi_created_date"`
	UpdatedAt time.Time `json:"pi_updated_date"`
}