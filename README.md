# Go API Gateway - Skeleton
This is a minimal skeleton for an API Gateway in Go with:
- routing (reverse proxy)
- JWT auth middleware
- Redis-backed rate limiting middleware (token bucket)
- Prometheus metrics endpoint
- Dockerfile and Kubernetes manifests (basic)

## Structure
- cmd/gateway/main.go         - entrypoint
- internal/proxy/proxy.go     - reverse proxy & routing
- internal/middleware/jwt.go  - JWT validation middleware
- internal/middleware/ratelimit.go - Redis rate limiter
- internal/config/config.go   - config loader (YAML)
- Dockerfile
- k8s/deployment.yaml
- docker-compose.yaml

## Quick start (dev)
1. Install Go 1.20+
2. `go run ./cmd/gateway`
3. Visit http://localhost:8080

This skeleton is intentionally minimal — implement production features as needed.
