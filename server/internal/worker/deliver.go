package worker

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/chaitanraj/HookFlow-Webhook/server/internal/events"
)

// outcome of one POST
type Result struct {
	StatusCode int
	Duration   time.Duration
	Err        error
}

// 2xx means delivered
func (r Result) Success() bool {
	return r.Err == nil && r.StatusCode >= 200 && r.StatusCode < 300
}

// worth trying again?
func (r Result) Retryable() bool {
	if r.Err != nil {
		return true
	}
	switch {
	case r.StatusCode >= 500:
		return true
	case r.StatusCode == http.StatusTooManyRequests, r.StatusCode == http.StatusRequestTimeout:
		return true
	default:
		return false
	}
}

// sends webhooks over HTTP
type Deliverer struct {
	client *http.Client
}

// client with timeout
func NewDeliverer(timeout time.Duration) *Deliverer {
	return &Deliverer{
		client: &http.Client{Timeout: timeout},
	}
}

// POST payload to endpoint
func (d *Deliverer) Deliver(ctx context.Context, t events.DeliveryTarget) Result {
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.URL, bytes.NewReader(t.Payload))
	if err != nil {
		return Result{Err: err}
	}

	// headers receiver needs
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "HookFlow/1.0")
	req.Header.Set("X-HookFlow-Event-ID", t.EventID)
	req.Header.Set("X-HookFlow-Event-Type", t.EventType)
	req.Header.Set("X-HookFlow-Timestamp", timestamp)
	req.Header.Set("X-HookFlow-Signature", sign(t.Secret, timestamp, t.Payload))
	start := time.Now()
	resp, err := d.client.Do(req)
	dur := time.Since(start)
	if err != nil {
		return Result{Duration: dur, Err: err}
	}
	defer resp.Body.Close()

	// drain body, reuse connection
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))

	return Result{StatusCode: resp.StatusCode, Duration: dur}
}

// HMAC-SHA256 of "timestamp.body"
func sign(secret, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}
