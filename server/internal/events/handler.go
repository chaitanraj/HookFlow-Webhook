package events

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/chaitanraj/HookFlow-Webhook/server/internal/httpx"
)

type EventStore interface {
	CreateEvent(ctx context.Context, e Event) error
}

type Handler struct {
	store EventStore
}

func NewHandler(store EventStore) *Handler {
	return &Handler{store: store}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, MaxPayloadBytes+4096)

	var req CreateEventRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			httpx.WriteError(w, http.StatusRequestEntityTooLarge, "request body too large")
			return
		}
		httpx.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if err := Validate(req); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, ErrPayloadTooLarge) {
			status = http.StatusRequestEntityTooLarge
		}
		httpx.WriteError(w, status, err.Error())
		return
	}

	id, err := newEventID()
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "could not generate id")
		return
	}

	event := Event{
		ID:         id,
		EventType:  req.EventType,
		EndpointID: req.EndpointID,
		Payload:    req.Payload,
		Status:     StatusQueued,
		CreatedAt:  time.Now().UTC(),
	}

	if err := h.store.CreateEvent(r.Context(), event); err != nil {
		if errors.Is(err, ErrEndpointNotFound) {
			httpx.WriteError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		log.Printf("create event %s: %v", event.ID, err)
		httpx.WriteError(w, http.StatusInternalServerError, "could not save event")
		return
	}

	httpx.WriteJSON(w, http.StatusAccepted, map[string]any{
		"id":     event.ID,
		"status": event.Status,
	})
}

func newEventID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "evt_" + hex.EncodeToString(b), nil
}
