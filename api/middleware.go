package api

import (
	"log"
	"net/http"
	"strings"
	"time"
)

// statusRecorder captures the status code so the logging middleware can report
// what was actually returned to the client.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.ResponseWriter.Write(b)
}

func addLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w}
			next.ServeHTTP(rec, r)

			status := rec.status
			if status == 0 {
				status = http.StatusOK
			}
			log.Printf(
				"%s %s -> %d (%s)\n",
				r.Method,
				r.URL.Path,
				status,
				time.Since(start).Round(time.Millisecond),
			)
		},
	)
}

func addCorsHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			// Check the origin is valid.
			origin := r.Header.Get("Origin")
			validOrigin := validateOrigin(origin)

			// If it is, allow CORS.
			if validOrigin {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Methods", "GET,PUT")
				w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length")
			} else if origin != "" {
				log.Printf("CORS: rejected origin %q\n", origin)
			}

			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		},
	)
}

func validateOrigin(origin string) bool {
	// Client running locally
	if strings.Index(origin, "http://localhost:") == 0 {
		return true
	}

	// Client running in prod
	return origin == "http://192.168.0.12:3333"
}
