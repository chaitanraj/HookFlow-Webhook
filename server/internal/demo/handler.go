package demo

import (
	"io"
	"net/http"

	"github.com/chaitanraj/HookFlow-Webhook/server/internal/httpx"
)

// demo receiver handler
type Handler struct{}

// build demo handler
func New() *Handler {
	return &Handler{}
}

// always succeeds
func (h *Handler) OK(w http.ResponseWriter, r *http.Request) {
	drain(w, r)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// always fails
func (h *Handler) Fail(w http.ResponseWriter, r *http.Request) {
	drain(w, r)
	httpx.WriteJSON(w, http.StatusInternalServerError, map[string]any{
		"ok":    false,
		"error": "demo failure",
	})
}

// discard limited body
func drain(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	_, _ = io.Copy(io.Discard, r.Body)
}
