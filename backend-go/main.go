package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type server struct {
	pool *pgxpool.Pool
}

type healthResponse struct {
	DB  string    `json:"db"`
	Now time.Time `json:"now"`
}

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("failed to create db pool: %v", err)
	}

	defer pool.Close()

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	err = pool.Ping(pingCtx)

	cancel()
	if err != nil {
		log.Fatalf("failed to ping db: %v", err)
	}
	log.Println("connected to PostgreSQL")

	srv := &server{pool: pool}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", srv.handleHealth)

	addr := "127.0.0.1:8080"
	log.Printf("listening on http://%s", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func (s *server) handleHealth(w http.ResponseWriter, r *http.Request) {
	queryCtx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	var resp healthResponse
	err := s.pool.QueryRow(queryCtx, "SELECT current_database(), NOW()").Scan(&resp.DB, &resp.Now)
	if err != nil {
		log.Printf("health query failed: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]bool{"ok": false})
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		log.Printf("json marshal failed: %v", err)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"ok":false}` + "\n"))
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	_, _ = w.Write(append(data, '\n'))
}
