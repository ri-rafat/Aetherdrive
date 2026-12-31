// recover_test.go — Phase 7 race-safe tests for panic recovery middleware.
// Proves: panics are caught, JSON 500 returned, server stays alive for
// subsequent requests, and http.ErrAbortHandler is re-panicked cleanly.
package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRecover_CatchesPanic(t *testing.T) {
	// Handler that panics.
	panickingHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("test panic")
	})

	// Wrap with Recover middleware.
	handler := Recover(panickingHandler)

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	// Should return 500.
	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500, got %d", w.Code)
	}

	// Should return JSON error envelope.
	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse JSON response: %v", err)
	}

	if resp["ok"] != false {
		t.Errorf("expected ok=false, got %v", resp["ok"])
	}

	errObj, ok := resp["error"].(map[string]interface{})
	if !ok {
		t.Fatal("expected error object in response")
	}

	if errObj["code"] != "INTERNAL_ERROR" {
		t.Errorf("expected code=INTERNAL_ERROR, got %v", errObj["code"])
	}
}

func TestRecover_ServerSurvivesPanic(t *testing.T) {
	// Handler that panics on first request, succeeds on second.
	callCount := 0
	handler := Recover(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		if callCount == 1 {
			panic("first request panics")
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	}))

	// First request — should panic and return 500.
	req1 := httptest.NewRequest("GET", "/test", nil)
	w1 := httptest.NewRecorder()
	handler.ServeHTTP(w1, req1)

	if w1.Code != http.StatusInternalServerError {
		t.Errorf("expected first request to return 500, got %d", w1.Code)
	}

	// Second request — should succeed (server survived the panic).
	req2 := httptest.NewRequest("GET", "/test", nil)
	w2 := httptest.NewRecorder()
	handler.ServeHTTP(w2, req2)

	if w2.Code != http.StatusOK {
		t.Errorf("expected second request to return 200, got %d", w2.Code)
	}

	if w2.Body.String() != "success" {
		t.Errorf("expected 'success' body, got %q", w2.Body.String())
	}
}

func TestRecover_ErrAbortHandlerRepanics(t *testing.T) {
	// Handler that returns http.ErrAbortHandler (clean abort signal).
	handler := Recover(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic(http.ErrAbortHandler)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	// Should re-panic, not log a false 500.
	defer func() {
		r := recover()
		if r == nil {
			t.Error("expected http.ErrAbortHandler to be re-panicked")
		}
		if r != http.ErrAbortHandler {
			t.Errorf("expected http.ErrAbortHandler, got %v", r)
		}
	}()

	handler.ServeHTTP(w, req)
}