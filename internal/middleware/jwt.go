package middleware

import (
    "context"
    "net/http"
    "strings"

    "github.com/golang-jwt/jwt/v5"
)

var JwtSigningKey = []byte("replace-with-secure-key")

// JWTAuthMiddleware validates JWT token and injects claims into context
func JWTAuthMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        auth := r.Header.Get("Authorization")
        if auth == "" {
            http.Error(w, "missing authorization header", http.StatusUnauthorized)
            return
        }
        parts := strings.SplitN(auth, " ", 2)
        if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
            http.Error(w, "invalid authorization header", http.StatusUnauthorized)
            return
        }
        tokenStr := parts[1]
        token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
            // Add checks for signing method if needed
            return JwtSigningKey, nil
        })
        if err != nil || !token.Valid {
            http.Error(w, "invalid token", http.StatusUnauthorized)
            return
        }
        // Attach token claims to context if needed
        ctx := context.WithValue(r.Context(), "claims", token.Claims)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
