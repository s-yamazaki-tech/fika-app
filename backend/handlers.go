package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type healthResponse struct {
	DB  string    `json:"db"`
	Now time.Time `json:"now"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		log.Printf("json marshal failed: %v", err)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"ok":false}` + "\n"))
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	w.Write(append(data, '\n'))
}
func (s *server) handleHealth(w http.ResponseWriter, r *http.Request) {
	queryCtx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	var resp healthResponse
	err := s.pool.QueryRow(queryCtx, "SELECT current_database(), NOW()").Scan(&resp.DB, &resp.Now)
	if err != nil {
		log.Printf("health query failed: %v", err)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"ok":false}` + "\n"))
		return
	}

	data, err := json.Marshal(resp)
	if err != nil {
		log.Printf("json marshal failed: %v", err)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"ok":false}` + "\n"))
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Write(append(data, '\n'))
}
