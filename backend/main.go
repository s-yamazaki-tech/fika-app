package main

import (
	"context"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

type server struct {
	pool *pgxpool.Pool
}

func main() {
	ctx := context.Background()
	pool, err := newDBPool(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	srv := &server{pool: pool}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", srv.handleHealth)
	mux.HandleFunc("POST /api/register", srv.handleRegister)
	mux.Handle("GET /", http.FileServer(http.Dir("../frontend")))
	mux.HandleFunc("POST /api/login", srv.handleLogin)

	addr := "127.0.0.1:8080"
	log.Printf("listening on http://%s", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
