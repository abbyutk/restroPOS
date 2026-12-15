package models
import "time"


type Property struct{
	ID int64 `json:"p_id"`
	ProjectName string `json:"p_project_name"`
	PropertyPricing *[]PropertyPricing `json:"p_property_pricing"`
	ProjectImages *[]ProjectImages `json:"p_project_images"`
	CreatedAt time.Time `json:"p_created_date"`
	UpdatedAt time.Time `json:"p_updated_date"`
}