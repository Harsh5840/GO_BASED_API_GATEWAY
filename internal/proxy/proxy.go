package proxy

import (
    "net/http"
    "net/http/httputil"
    "net/url"

    "github.com/prometheus/client_golang/prometheus/promhttp"
)

// ReverseProxyHandler returns an http.HandlerFunc that proxies requests to targetURL
func ReverseProxyHandler(targetURL string) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        target, _ := url.Parse(targetURL)
        proxy := httputil.NewSingleHostReverseProxy(target)
        // Optionally modify request here (headers, tracing, etc.)
        proxy.ServeHTTP(w, r)
    }
}

// PromHandler exposes Prometheus metrics endpoint handler
func PromHandler() http.Handler {
    return promhttp.Handler()
}
