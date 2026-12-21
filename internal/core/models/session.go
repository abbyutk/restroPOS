package models

import (
	"restro-pos/internal/core/events"
	"time"
)

type Session struct {
	Id            string     `json:"id"`
	CreatedBy     string     `json:"created_by"`
	RestaurantId  string     `json:"restaurant_id"`
	TableId       string     `json:"table_id"`
	Status        string     `json:"status"`
	PaymentStatus string     `json:"payment_status"`
	ClosedBy      string     `json:"closed_by,omitempty"`
	ClosedReason  string     `json:"closed_reason,omitempty"`
	OpenedAt      time.Time  `json:"opened_at"`
	ClosedAt      *time.Time `json:"closed_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

const (
	SessionStarted events.EventType = "session.started"
	SessionEnded   events.EventType = "session.ended"
)
