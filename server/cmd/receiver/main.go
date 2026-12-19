// Sample receiver: fake ChaiKart for local testing.
// Real destinations own this code, not HookFlow.
// Shows how to verify HookFlow signatures.
// FAIL_RATE=0-100 simulates server failures.
package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strconv"
)

// must match endpoints.signing_secret
const secret = "dev_secret_123"

func main() {
	failRate := envInt("FAIL_RATE", 0)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /webhooks", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			http.Error(w, "bad body", http.StatusBadRequest)
			return
		}

		// verify HookFlow signature
		ts := r.Header.Get("X-HookFlow-Timestamp")
		sig := r.Header.Get("X-HookFlow-Signature")
		if !validSignature(ts, body, sig) {
			log.Println("rejected: bad signature")
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}
		id := r.Header.Get("X-HookFlow-Event-ID")
		evType := r.Header.Get("X-HookFlow-Event-Type")

		// simulate a broken server
		if rand.Intn(100) < failRate {
			log.Printf("FAIL %s (%s)", id, evType)
			http.Error(w, "simulated failure", http.StatusInternalServerError)
			return
		}

		log.Printf("OK   %s (%s): %s", id, evType, body)
		w.WriteHeader(http.StatusOK)
	})
	log.Printf("receiver on :9000 (fail rate %d%%)", failRate)
	log.Fatal(http.ListenAndServe(":9000", mux))
}

// recompute HMAC and compare
func validSignature(ts string, body []byte, got string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ts))
	mac.Write([]byte("."))
	mac.Write(body)
	want := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(want), []byte(got))
}

// read int env, with default
func envInt(key string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(key)); err == nil {
		return v
	}
	return def
}
