// Package httpx holds tiny shared HTTP helpers for module handlers.
package httpx

import (
	"encoding/json"
	"net/http"

	"aetherdrive/internal/pkg/apierr"
)

// MaxBodyBytes caps JSON request bodies. API payloads here are small
// metadata; file bodies never pass through JSON handlers (Phase 2 streams
// them separately, zero-RAM-buffering rule).
const MaxBodyBytes = 16 * 1024

// DecodeJSON parses a size-capped JSON request body into dst. On failure it
// writes a 400 envelope and returns false — callers simply return.
func DecodeJSON(w http.ResponseWriter, req *http.Request, dst interface{}) bool {
	req.Body = http.MaxBytesReader(w, req.Body, MaxBodyBytes)
	dec := json.NewDecoder(req.Body)
	if err := dec.Decode(dst); err != nil {
		apierr.Write(w, apierr.BadRequest("bad_request", "invalid JSON body"))
		return false
	}
	return true
}
