package events

import (
	"encoding/json"
	"time"
)

type Status string

const (
	StatusQueued     Status = "queued"
	StatusProcessing Status = "processing"
	StatusDelivered  Status = "delivered"
	StatusRetrying   Status = "retrying"
	StatusDeadLetter Status = "dead_letter"
)

type CreateEventRequest struct {
	EventType  string          `json:"event_type"`
	EndpointID string          `json:"endpoint_id"`
	Payload    json.RawMessage `json:"payload"`
}

type Event struct {
	ID         string          `json:"id"`
	EventType  string          `json:"event_type"`
	EndpointID string          `json:"endpoint_id"`
	Payload    json.RawMessage `json:"payload"`
	Status     Status          `json:"status"`
	CreatedAt  time.Time       `json:"created_at"`
}

// everything needed to deliver
type DeliveryTarget struct {
	EventID   string
	EventType string
	Payload   json.RawMessage
	Status    Status
	URL       string
	Secret    string
}

// result of one delivery try
type Attempt struct {
	EventID    string
	Number     int
	StatusCode int
	Succeeded  bool
	DurationMS int
	Error      string
}
