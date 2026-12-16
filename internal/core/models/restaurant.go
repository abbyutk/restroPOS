package models

import "time"

type Restaurant struct {
	Id               string    `json:"id"`
	CreatedBy        string    `json:"created_by"`
	Name             string    `json:"name"`
	Slug             string    `json:"slug"`
	Phone            string    `json:"phone"`
	PhoneCountryCode string    `json:"phone_country_code"`
	StreetAddress1   string    `json:"street_address_1"`
	StreetAddress2   string    `json:"street_address_2"`
	City             string    `json:"city"`
	ZipCode          string    `json:"zip_code"`
	Province         string    `json:"province"`
	Landmark         string    `json:"landmark"`
	CountryCode      string    `json:"country_code"`
	Currency         string    `json:"currency"`
	TaxRateBps       int       `json:"tax_rate_bps"`
	OnboardingStep   string    `json:"onboarding_step"`
	IsPublished      bool      `json:"is_published"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
