package models

import (
	"restro-pos/internal/core/events"
	"time"
)

type OrderItem struct {
	Id               string `json:"id"`
	OrderId          string `json:"order_id"`
	DishId           string `json:"dish_id,omitempty"`
	DishNameSnapshot string `json:"dish_name_snapshot"`
	UnitPriceCents   int    `json:"unit_price_cents"`
	Quantity         int    `json:"quantity"`
}

type Order struct {
	Id              string      `json:"id"`
	CreatedBy       string      `json:"created_by"`
	RestaurantId    string      `json:"restaurant_id"`
	TableId         string      `json:"table_id"`
	SessionId       string      `json:"session_id"`
	TicketNumber    int         `json:"ticket_number"`
	Status          string      `json:"status"`
	SubtotalCents   int         `json:"subtotal_cents"`
	TaxCents        int         `json:"tax_cents"`
	TotalCents      int         `json:"total_cents"`
	Notes           string      `json:"notes,omitempty"`
	StatusUpdatedBy string      `json:"status_updated_by,omitempty"`
	CreatedAt       time.Time   `json:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at"`
	Items           []OrderItem `json:"items,omitempty"`
	TableNumber     string      `json:"table_number,omitempty"`
}

const (
	OrderCreated events.EventType = "order.received"
	OrderUpdated events.EventType = "order.update"
)
