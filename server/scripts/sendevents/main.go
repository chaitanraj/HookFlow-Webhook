// This script sends a batch of fake payment and refund events to the local
// HookFlow API so you can test how it handles many events at once.
// When it finishes, it shows how many were sent, how many succeeded or failed,
// and how long it took.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"sort"
	"sync"
	"time"
)

const targetURL = "http://localhost:8080/api/v1/events"

var eventTypes = []string{"payment.success", "payment.failed", "refund.processed"}

type eventPayload struct {
	Amount   int    `json:"amount"`
	Customer string `json:"customer"`
	OrderID  string `json:"order_id"`
}

type eventRequest struct {
	EventType  string       `json:"event_type"`
	EndpointID string       `json:"endpoint_id"`
	Payload    eventPayload `json:"payload"`
}

// Build request body
func buildBody(i int) ([]byte, error) {
	req := eventRequest{
		EventType:  eventTypes[i%len(eventTypes)],
		EndpointID: "chaikart-main",
		Payload: eventPayload{
			Amount:   rand.Intn(4901) + 100,
			Customer: fmt.Sprintf("user%d@example.com", i),
			OrderID:  fmt.Sprintf("ord_%d", i),
		},
	}
	return json.Marshal(req)
}

// Send one event
func sendEvent(client *http.Client, i int) (int, error) {
	body, err := buildBody(i)
	if err != nil {
		return 0, err
	}
	resp, err := client.Post(targetURL, "application/json", bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	return resp.StatusCode, nil
}

// Run load test
func main() {
	n := flag.Int("n", 50, "number of requests")
	c := flag.Int("c", 10, "max concurrent requests")
	flag.Parse()

	if *c < 1 {
		*c = 1
	}

	// Shared HTTP client
	client := &http.Client{Timeout: 10 * time.Second}

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		statuses = map[int]int{}
		errCount int
		firstErr error
	)
	sem := make(chan struct{}, *c)
	start := time.Now()

	// Dispatch concurrent requests
	for i := 0; i < *n; i++ {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int) {
			defer wg.Done()
			defer func() { <-sem }()
			code, err := sendEvent(client, i)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errCount++
				if firstErr == nil {
					firstErr = err
				}
				return
			}
			statuses[code]++
		}(i)
	}
	wg.Wait()
	elapsed := time.Since(start)

	// Print summary
	fmt.Printf("Total sent: %d\n", *n)
	codes := make([]int, 0, len(statuses))
	for code := range statuses {
		codes = append(codes, code)
	}
	sort.Ints(codes)
	fmt.Println("Status codes:")
	for _, code := range codes {
		fmt.Printf("  %d: %d\n", code, statuses[code])
	}
	fmt.Printf("Errors: %d\n", errCount)
	if firstErr != nil {
		fmt.Printf("First error: %v\n", firstErr)
	}
	fmt.Printf("Elapsed: %s\n", elapsed)
}
