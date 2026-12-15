package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

// TestContentSecurityPolicy asserts every route sends the CSP and no HSTS.
func TestContentSecurityPolicy(t *testing.T) {
	h := router(t.Context(), nil, nil, nil, "secret", prometheus.NewRegistry())
	for _, path := range []string{"/", "/healthz", "/favicon.ico"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "https://hayden.example.com"+path, nil))
		if got := rec.Header().Get("Content-Security-Policy"); got != csp {
			t.Errorf("%s: Content-Security-Policy = %q, want %q", path, got, csp)
		}
		if got := rec.Header().Get("Strict-Transport-Security"); got != "" {
			t.Errorf("%s: Strict-Transport-Security = %q, want empty", path, got)
		}
	}
}
