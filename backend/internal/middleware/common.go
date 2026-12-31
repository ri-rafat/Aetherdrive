// Package middleware provides the small shared HTTP middleware layer.
// Standard net/http only — no frameworks (00_AI_RULES.md §2).
package middleware

import (
	"log"
	"net/http"
	"runtime/debug"
	"strings"
	"time"
)

// MaxAPIBodyBytes caps non-upload API request bodies (2 MB) so no client
// can OOM the server with a huge JSON/form payload.
const MaxAPIBodyBytes = 2 * 1024 * 1024

// statusRecorder captures the response status code for logging.
type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int64
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	n, err := r.ResponseWriter.Write(b)
	r.bytes += int64(n)
	return n, err
}

// Unwrap exposes the underlying writer to http.ResponseController.
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// Logging logs one line per request: method, path, status, bytes, duration.
// Deliberately cheap — no reflection, no body capture (zero-buffering rule).
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, req)
		log.Printf("%s %s -> %d %dB in %s",
			req.Method, req.URL.Path, rec.status, rec.bytes, time.Since(start).Round(time.Microsecond))
	})
}

// Recovery converts panics into 500 JSON responses and keeps the server alive.
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("panic recovered: %v\n%s", r, debug.Stack())
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte(`{"ok":false,"data":null,"error":{"code":"internal","message":"internal server error"}}`))
			}
		}()
		next.ServeHTTP(w, req)
	})
}

// SecurityHeaders sets conservative headers for the SPA + API.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "SAMEORIGIN")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, req)
	})
}

// isChunkUpload reports whether the request is a raw upload-chunk PUT,
// which has its own exact per-chunk MaxBytesReader cap.
func isChunkUpload(req *http.Request) bool {
	return req.Method == http.MethodPut &&
		strings.HasPrefix(req.URL.Path, "/api/v1/uploads/") &&
		strings.Contains(req.URL.Path, "/chunk/")
}

// isPublicShareUpload reports whether the request is a Phase 5A File Drop
// multipart upload, which carries its own settings-driven size cap.
func isPublicShareUpload(req *http.Request) bool {
	return req.Method == http.MethodPost &&
		strings.HasPrefix(req.URL.Path, "/api/v1/public/shares/") &&
		strings.HasSuffix(req.URL.Path, "/upload")
}

// BodyLimit caps every non-chunk API request body at 2 MB.
func BodyLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Body != nil && strings.HasPrefix(req.URL.Path, "/api/") &&
			!isChunkUpload(req) && !isPublicShareUpload(req) {
			req.Body = http.MaxBytesReader(w, req.Body, MaxAPIBodyBytes)
		}
		next.ServeHTTP(w, req)
	})
}
