package models

import "time"

type Customer struct {
	Id               string    `json:"customer_id"`
	Name             string    `json:"customer_name"`
	Phone            string    `json:"customer_phone"`
	PhoneCountryCode string    `json:"phone_country_code"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
	LastLoggedInAt   time.Time `json:"last_logged_in_time"`
	Status           string    `json:"user_status"`
	IsActive         bool      `json:"is_active"`
}
