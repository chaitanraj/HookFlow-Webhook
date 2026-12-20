package events

import (
	"encoding/json"
	"errors"
	"strings"
)

const MaxPayloadBytes = 256 * 1024

var (
	ErrMissingEventType  = errors.New("event_type is required")
	ErrMissingEndpointID = errors.New("endpoint_id is required")
	ErrMissingPayload    = errors.New("payload is required")
	ErrInvalidPayload    = errors.New("payload must be valid JSON")
	ErrPayloadTooLarge   = errors.New("payload exceeds 256 KB")
	ErrEndpointNotFound  = errors.New("endpoint_id does not exist")
	ErrEventNotFound     = errors.New("event not found")
	ErrEndpointExists    = errors.New("endpoint id already exists")
	ErrNotReplayable     = errors.New("only dead_letter events can be replayed")
)

func Validate(req CreateEventRequest) error {
	if strings.TrimSpace(req.EventType) == "" {
		return ErrMissingEventType
	}
	if strings.TrimSpace(req.EndpointID) == "" {
		return ErrMissingEndpointID
	}
	if len(req.Payload) == 0 || string(req.Payload) == "null" {
		return ErrMissingPayload
	}
	if len(req.Payload) > MaxPayloadBytes {
		return ErrPayloadTooLarge
	}
	if !json.Valid(req.Payload) {
		return ErrInvalidPayload
	}
	return nil
}
