package models

import "time"

type URLContext struct {
	ContextId int64 `json:"context_id"`
	PageType string `json:"page_type"`
	PropertyId int64 `json:"property_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UrlRegistry struct {
	RegistryId int64 `json:"registry_id"`
	ContextId int64 `json:"context_id"`
	URLSlug string `json:"url_slug"`
	IsActive bool `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type URLDetails struct {
	Registry UrlRegistry `json:"registry"`
	Context URLContext `json:"context"`
}