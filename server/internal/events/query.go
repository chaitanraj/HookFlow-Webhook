package events

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/chaitanraj/HookFlow-Webhook/server/internal/httpx"
	"github.com/chaitanraj/HookFlow-Webhook/server/internal/queue"
)

// what dashboard reads need
type QueryStore interface {
	ListEvents(ctx context.Context, status string, limit int) ([]EventSummary, error)
	GetEvent(ctx context.Context, id string) (EventDetail, error)
	MarkForReplay(ctx context.Context, id string) (int, error)
}

// what replay needs from Redis
type JobPublisher interface {
	Publish(ctx context.Context, job queue.Job) (string, error)
}

// serves dashboard endpoints
type QueryHandler struct {
	store QueryStore
	queue JobPublisher
}

// build query handler
func NewQueryHandler(store QueryStore, q JobPublisher) *QueryHandler {
	return &QueryHandler{store: store, queue: q}
}

// GET /events?status=&limit=
func (h *QueryHandler) List(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	if status != "" && !validStatus(Status(status)) {
		httpx.WriteError(w, http.StatusBadRequest, "unknown status")
		return
	}

	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 200 {
			httpx.WriteError(w, http.StatusBadRequest, "limit must be 1-200")
			return
		}
		limit = n
	}

	list, err := h.store.ListEvents(r.Context(), status, limit)
	if err != nil {
		log.Printf("list events: %v", err)
		httpx.WriteError(w, http.StatusInternalServerError, "could not list events")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, list)
}
// GET /events/{id}
func (h *QueryHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	detail, err := h.store.GetEvent(r.Context(), id)
	if errors.Is(err, ErrEventNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "event not found")
		return
	}
	if err != nil {
		log.Printf("get event %s: %v", id, err)
		httpx.WriteError(w, http.StatusInternalServerError, "could not load event")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, detail)
}

// POST /events/{id}/replay
func (h *QueryHandler) Replay(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	attempts, err := h.store.MarkForReplay(r.Context(), id)
	if errors.Is(err, ErrNotReplayable) {
		httpx.WriteError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		log.Printf("replay %s: %v", id, err)
		httpx.WriteError(w, http.StatusInternalServerError, "could not replay event")
		return
	}

	// queue the next attempt
	next := attempts + 1
	if _, err := h.queue.Publish(context.WithoutCancel(r.Context()), queue.Job{EventID: id, Attempt: next}); err != nil {
		log.Printf("replay publish %s: %v", id, err)
		httpx.WriteError(w, http.StatusInternalServerError, "could not queue replay")
		return
	}

	httpx.WriteJSON(w, http.StatusAccepted, map[string]any{
		"id":      id,
		"status":  StatusQueued,
		"attempt": next,
	})
}

// is it a real status?
func validStatus(s Status) bool {
	switch s {
	case StatusQueued, StatusProcessing, StatusDelivered, StatusRetrying, StatusDeadLetter:
		return true
	}
	return false
}
