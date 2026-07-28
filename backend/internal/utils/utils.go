// Package utils holds transport-level HTTP helpers that are independent of any
// particular feature: strict JSON decoding, consistent JSON responses and
// errors, and shared middleware. Keeping them here lets every handler reuse the
// same behavior.
package utils

import (
	"encoding/json"
	"io"
	"net/http"
)

// maxBodyBytes caps request bodies to guard against oversized payloads.
const maxBodyBytes = 1 << 20 // 1 MiB

// errorResponse is the consistent JSON shape for all error replies.
type errorResponse struct {
	Error string `json:"error"`
}

// errExtraData signals that the body contained more than one JSON value.
type decodeError struct{ msg string }

func (e *decodeError) Error() string { return e.msg }

var errExtraData = &decodeError{"unexpected data after JSON body"}

// DecodeJSON reads and strictly decodes a single JSON request body into T,
// rejecting unknown fields and any trailing data.
func DecodeJSON[T any](r *http.Request) (T, error) {
	var v T
	r.Body = http.MaxBytesReader(nil, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		return v, err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return v, errExtraData
	}
	return v, nil
}

// WriteJSON serializes v as JSON with the given status code.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError writes a consistent JSON error response ({ "error": message }).
func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, errorResponse{Error: message})
}

// WithCommonHeaders applies CORS and security headers shared by all routes and
// short-circuits CORS preflight (OPTIONS) requests.
func WithCommonHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
