Internal packages:
- proxy: reverse proxy helpers & prometheus handler
- middleware: JWT auth & Redis rate limiter
- config: config loader (YAML)

Implement production-ready components:
- secure JWT key management (Vault/Env)
- robust rate limiting (Lua scripts for Redis token bucket)
- metrics & tracing instrumentation
