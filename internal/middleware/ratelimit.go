package middleware

import (
    "context"
    "fmt"
    "net/http"
    "time"

    "github.com/go-redis/redis/v8"
)

// minimal Redis client init (replace with proper config/init)
var redisClient = redis.NewClient(&redis.Options{
    Addr: "localhost:6379",
})

// RedisRateLimitMiddleware implements a simple token-bucket per-key limiter using Redis INCR with expiry.
func RedisRateLimitMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        ctx := context.Background()
        // Key could be per-user or per-IP. Here we use IP as an example.
        ip := r.RemoteAddr
        key := "rl:" + ip

        // limit config (simple): allow 100 requests per minute
        limit := 100
        window := time.Minute

        val, err := redisClient.Incr(ctx, key).Result()
        if err != nil {
            http.Error(w, "rate limiter error", http.StatusInternalServerError)
            return
        }
        if val == 1 {
            // first increment -> set expiry
            redisClient.Expire(ctx, key, window)
        }
        if val > int64(limit) {
            w.Header().Set("Retry-After", fmt.Sprintf("%d", int(window.Seconds())))
            http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
            return
        }
        next.ServeHTTP(w, r)
    })
}
