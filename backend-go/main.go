package main

import (
    "fmt"
    "log"
    "net/http"
)

func main() {
    mux := http.NewServeMux()

    mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "text/plain; charset=utf-8")
        fmt.Fprintln(w, "ok")
    })

    addr := "127.0.0.1:8080"
    log.Printf("listening on http://%s\n", addr)
    err := http.ListenAndServe(addr, mux)

    if err != nil {
        log.Fatal(err)
    }
}