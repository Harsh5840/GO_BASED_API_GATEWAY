package main

import (
    "context"
    "log"
    "net/http"
    "os"
    "time"

    "github.com/gorilla/mux"
    "github.com/youruser/go-api-gateway/internal/middleware"
    "github.com/youruser/go-api-gateway/internal/proxy"
)

func main() {
    r := mux.NewRouter()

    // Health
    r.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        w.Write([]byte("OK"))
    })

    // Prometheus metrics placeholder
    r.Handle("/metrics", proxy.PromHandler())

    // Protected routes - simple example proxying to backend
    api := r.PathPrefix("/api").Subrouter()
    api.Use(middleware.JWTAuthMiddleware)       // JWT middleware
    api.Use(middleware.RedisRateLimitMiddleware) // Rate limiter middleware

    // proxy any /api/{rest:.*} to backend service (example)
    api.PathPrefix("/").HandlerFunc(proxy.ReverseProxyHandler("http://localhost:9090"))

    srv := &http.Server{
        Handler:      r,
        Addr:         ":8080",
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    log.Println("Starting gateway on :8080")
    if err := srv.ListenAndServe(); err != nil {
        log.Println("server stopped:", err)
        os.Exit(1)
    }
}
