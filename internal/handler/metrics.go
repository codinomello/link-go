package handler

import (
	"fmt"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"
)

// Metrics records aggregate request counts and elapsed time.
type Metrics struct {
	requests atomic.Uint64
	nanos    atomic.Uint64
}

func (m *Metrics) Observe(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		defer func() {
			elapsed := time.Since(start)
			m.requests.Add(1)
			m.nanos.Add(uint64(elapsed))
			logger.InfoContext(r.Context(), "http request", "method", r.Method, "route", r.Pattern, "duration", elapsed)
		}()
		next.ServeHTTP(w, r)
	})
}

func (m *Metrics) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	_, _ = fmt.Fprintf(w, "# TYPE link_go_http_requests_total counter\nlink_go_http_requests_total %d\n# TYPE link_go_http_duration_seconds_total counter\nlink_go_http_duration_seconds_total %g\n", m.requests.Load(), float64(m.nanos.Load())/float64(time.Second))
}
