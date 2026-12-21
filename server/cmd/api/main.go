package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/chaitanraj/HookFlow-Webhook/server/internal/config"
	"github.com/chaitanraj/HookFlow-Webhook/server/internal/demo"
	"github.com/chaitanraj/HookFlow-Webhook/server/internal/dispatcher"
	"github.com/chaitanraj/HookFlow-Webhook/server/internal/endpoints"
	"github.com/chaitanraj/HookFlow-Webhook/server/internal/events"
	"github.com/chaitanraj/HookFlow-Webhook/server/internal/httpx"
	"github.com/chaitanraj/HookFlow-Webhook/server/internal/queue"
	"github.com/chaitanraj/HookFlow-Webhook/server/internal/store"
	"github.com/chaitanraj/HookFlow-Webhook/server/internal/worker"
	"github.com/joho/godotenv"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func healthFunc(w http.ResponseWriter, r *http.Request) {

	w.Write([]byte("Server is running on 8080"))
}

func run() error {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := store.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	q, err := queue.New(ctx, cfg.RedisURL)
	if err != nil {
		return err
	}
	defer q.Close()

	if err := q.EnsureGroup(ctx); err != nil {
		return err
	}
	log.Println("connected to Postgres and Redis")

	h := events.NewHandler(db)
	qh := events.NewQueryHandler(db, q)
	eh := endpoints.NewHandler(db)
	// start outbox dispatcher
	disp := dispatcher.New(db, q)
	go disp.Run(ctx)

	pool := worker.NewPool(db, q, worker.NewDeliverer(10*time.Second), 10)
	go worker.NewScheduler(q).Run(ctx)
	go worker.NewReclaimer(pool).Run(ctx)
	poolDone := make(chan struct{})
	go func() {
		defer close(poolDone)
		pool.Run(ctx)
	}()
	defer func() {
		stop()
		<-poolDone
	}()

	demoH := demo.New()
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthFunc)
	mux.HandleFunc("POST /api/v1/endpoints", eh.Create)
	mux.HandleFunc("POST /api/v1/events", h.Create)
	mux.HandleFunc("GET /api/v1/events", qh.List)
	mux.HandleFunc("GET /api/v1/events/{id}", qh.Get)
	mux.HandleFunc("POST /api/v1/events/{id}/replay", qh.Replay)
	mux.HandleFunc("POST /demo/ok", demoH.OK)
	mux.HandleFunc("POST /demo/fail", demoH.Fail)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpx.CORS(cfg.CORSOrigin, mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		log.Printf("API listening on %s", srv.Addr)
		errCh <- srv.ListenAndServe()
	}()
	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
		log.Println("shutting down...")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
