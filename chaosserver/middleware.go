package chaosserver

import (
	"fmt"
	"net/http"

	"github.com/mickamy/gochaos/chaos"
)

// Middleware injects faults before calling the next handler.
// When an error is injected, it returns 503 Service Unavailable.
func Middleware(engine *chaos.Engine, tag string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if engine != nil {
			if err := engine.Maybe(r.Context(), tag); err != nil {
				http.Error(w, fmt.Sprintf("chaos injected: %s", err.Error()), http.StatusServiceUnavailable)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
