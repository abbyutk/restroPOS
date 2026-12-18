package events

import "time"

type EventType string

type Event struct {
	Type      EventType      `json:"event_type"`
	Message   string         `json:"message"`
	Payload   map[string]any `json:"payload"`
	TimeStamp time.Time      `json:"timestamp"`
}
