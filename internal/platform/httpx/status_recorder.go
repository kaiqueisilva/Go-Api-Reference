// Package httpx holds small net/http helpers shared across the handler and
// metrics middleware, so response-status capturing has one implementation.
package httpx

import "net/http"

// StatusRecorder wraps http.ResponseWriter to capture the status code
// passed to WriteHeader, which the standard library does not otherwise
// expose after the fact.
type StatusRecorder struct {
	http.ResponseWriter
	Status int
}

// NewStatusRecorder returns a StatusRecorder defaulting to 200 OK, matching
// net/http's behavior when a handler never calls WriteHeader explicitly.
func NewStatusRecorder(w http.ResponseWriter) *StatusRecorder {
	return &StatusRecorder{ResponseWriter: w, Status: http.StatusOK}
}

func (r *StatusRecorder) WriteHeader(status int) {
	r.Status = status
	r.ResponseWriter.WriteHeader(status)
}
