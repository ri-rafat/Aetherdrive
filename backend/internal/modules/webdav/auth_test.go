package webdav

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"aetherdrive/internal/pkg/authctx"
)

type stubAuth struct{}

func (stubAuth) FindUserForBasic(_ context.Context, ident string) (*authctx.User, error) {
	return &authctx.User{
		ID: ident, Username: ident, IsActive: true, IsApproved: true, UpdatedAt: "2026-01-01T00:00:00Z",
	}, nil
}

func (stubAuth) VerifyWebDAVCredentials(_ context.Context, ident, _ string) (*authctx.User, error) {
	return &authctx.User{
		ID: ident, Username: ident, IsActive: true, IsApproved: true, UpdatedAt: "2026-01-01T00:00:00Z",
	}, nil
}

// TestCredAuthConcurrentCache hammers the credential cache with concurrent
// reads/writes to prove the mutex-protected map is race-free.
func TestCredAuthConcurrentCache(t *testing.T) {
	a := NewCredAuth(stubAuth{})
	const workers = 40

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			ident := fmt.Sprintf("user-%d", n%8)
			for j := 0; j < 20; j++ {
				u, ok := a.authenticate(context.Background(), ident, "pw")
				if !ok || u == nil {
					t.Errorf("authenticate(%s) failed", ident)
					return
				}
			}
		}(i)
	}
	wg.Wait()

	a.mu.Lock()
	size := len(a.cache)
	a.mu.Unlock()
	if size == 0 || size > 512 {
		t.Fatalf("unexpected cache size %d", size)
	}
}
