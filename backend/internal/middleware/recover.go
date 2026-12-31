// recover.go — Phase 7 global panic recovery middleware.
// Wraps the root HTTP handler as the outermost middleware. On any recover()
// panic: log method, path, error, and debug.Stack(); write a clean JSON 500
// envelope if headers not yet written. Re-panic http.ErrAbortHandler without
// logging a false 500 (Go 1.20+ graceful handler abort signal).
package middleware

import (
	"log"
	"net/http"
	"runtime/debug"
)

// Recover converts panics into 500 JSON responses and keeps the server alive.
// This is the outermost middleware — one failing request can NEVER crash the
// server process. Re-panics http.ErrAbortHandler to let net/http handle it.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		defer func() {
			r := recover()
			if r == nil {
				return
			}
			// Re-panic http.ErrAbortHandler — this is a clean abort signal
			// from net/http (e.g. client disconnected mid-response). Never
			// log it as a 500 error.
			if err, ok := r.(error); ok && err == http.ErrAbortHandler {
				panic(r)
			}
			log.Printf("panic recovered: %s %s — %v\n%s",
				req.Method, req.URL.Path, r, debug.Stack())
			// Write clean JSON 500 envelope if headers not yet sent.
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"ok":false,"data":null,"error":{"code":"INTERNAL_ERROR","message":"internal server error"}}`))
		}()
		next.ServeHTTP(w, req)
	})
}