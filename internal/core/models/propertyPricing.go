package models

import "time"
type PropertyPricing struct {
	PropertyPricingID int64 `json:"pp_id"`
	PropertyID int64 `json:"pp_property_id"`
	Price float64 `json:"pp_price"`
    PriceUnit string `json:"pp_price_unit"`
	CreatedAt time.Time `json:"pp_created_date"`
	UpdatedAt time.Time `json:"pp_updated_date"`
}