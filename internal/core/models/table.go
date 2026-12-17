package models

import "time"

type Table struct {
	Id           string    `json:"id"`
	RestaurantId string    `json:"restaurant_id"`
	TableNumber  string    `json:"table_number"`
	QrToken      string    `json:"qr_token"`
	IsActive     bool      `json:"is_active"`
	CreatedBy    string    `json:"created_by"`
	UpdatedBy    string    `json:"updated_by"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
