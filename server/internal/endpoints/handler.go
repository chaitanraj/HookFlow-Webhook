package endpoints

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"time"

	"github.com/chaitanraj/HookFlow-Webhook/server/internal/events"
	"github.com/chaitanraj/HookFlow-Webhook/server/internal/httpx"
)

// what handler needs from DB
type Store interface {
	CreateEndpoint(ctx context.Context, id, url, secret string) (time.Time, error)
}

// serves endpoint routes
type Handler struct {
	store Store
}

// build endpoints handler
func NewHandler(store Store) *Handler {
	return &Handler{store: store}
}

// what client sends
type createRequest struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}

// lowercase, digits, dashes
var idPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{2,63}$`)

// POST /endpoints
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 64*1024)

	var req createRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if !idPattern.MatchString(req.ID) {
		httpx.WriteError(w, http.StatusBadRequest, "id must be 3-64 chars: a-z, 0-9, dashes")
		return
	}
	if err := validateURL(req.URL); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	secret, err := newSecret()
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "could not generate secret")
		return
	}

	createdAt, err := h.store.CreateEndpoint(r.Context(), req.ID, req.URL, secret)
	if errors.Is(err, events.ErrEndpointExists) {
		httpx.WriteError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		log.Printf("create endpoint %s: %v", req.ID, err)
		httpx.WriteError(w, http.StatusInternalServerError, "could not save endpoint")
		return
	}

	// secret shown only now
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{
		"id":             req.ID,
		"url":            req.URL,
		"signing_secret": secret,
		"created_at":     createdAt,
	})
}

// must be absolute http(s) URL
func validateURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return errors.New("url must be a valid absolute URL")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("url must start with http:// or https://")
	}
	return nil
}

// random whsec_ signing secret
func newSecret() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "whsec_" + hex.EncodeToString(b), nil
}
