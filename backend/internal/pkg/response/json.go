// Package response implements the canonical AetherDrive JSON envelope
// defined in architecture/03_API_CONTRACT.md:
//
//	{ "ok": true,  "data": ..., "error": null }
//	{ "ok": false, "data": null, "error": { "code": "...", "message": "..." } }
package response

import (
	"encoding/json"
	"net/http"
)

// Envelope is the single JSON shape for every API response.
type Envelope struct {
	OK    bool        `json:"ok"`
	Data  interface{} `json:"data"`
	Error *APIError   `json:"error"`
}

// APIError is a machine-readable error descriptor.
type APIError struct {
	Code           string `json:"code"`
	Message        string `json:"message"`
	RetryAfterSecs int    `json:"retry_after_secs,omitempty"`
}

// Write emits an envelope with the given HTTP status.
func Write(w http.ResponseWriter, status int, env Envelope) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	// Envelopes are small metadata payloads only — file bodies never pass here
	// (zero-RAM-buffering rule, 00_AI_RULES.md §3).
	_ = json.NewEncoder(w).Encode(env)
}

// OK writes a 200 success envelope.
func OK(w http.ResponseWriter, data interface{}) {
	Write(w, http.StatusOK, Envelope{OK: true, Data: data, Error: nil})
}

// Created writes a 201 success envelope.
func Created(w http.ResponseWriter, data interface{}) {
	Write(w, http.StatusCreated, Envelope{OK: true, Data: data, Error: nil})
}

// Fail writes an error envelope with a stable snake_case code.
func Fail(w http.ResponseWriter, status int, code, message string) {
	Write(w, status, Envelope{
		OK:    false,
		Data:  nil,
		Error: &APIError{Code: code, Message: message},
	})
}

// FailRetry writes an error envelope carrying retry_after_secs (lockout).
func FailRetry(w http.ResponseWriter, status int, code, message string, retryAfterSecs int) {
	Write(w, status, Envelope{
		OK:    false,
		Data:  nil,
		Error: &APIError{Code: code, Message: message, RetryAfterSecs: retryAfterSecs},
	})
}
