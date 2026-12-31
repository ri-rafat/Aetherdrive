package files

import (
	"fmt"
	"sync"
	"testing"
)

// TestStreamTokenStoreConcurrent exercises concurrent mint/lookup/prune on a
// local store under the race detector. No goroutine may observe corrupt
// state, and the active-entry cap must never be exceeded.
func TestStreamTokenStoreConcurrent(t *testing.T) {
	store := &streamTokenStore{entries: map[string]streamTokenEntry{}}
	const workers = 48

	var wg sync.WaitGroup
	var mu sync.Mutex
	issued := make([]string, 0, workers*4)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			for j := 0; j < 4; j++ {
				tok, _, err := store.issue(fmt.Sprintf("file-%d-%d", n, j), fmt.Sprintf("user-%d", n), "a.txt")
				if err != nil {
					t.Errorf("issue: %v", err)
					return
				}
				mu.Lock()
				issued = append(issued, tok)
				mu.Unlock()
				if _, ok := store.lookup(tok); !ok {
					t.Errorf("fresh token %q should resolve", tok)
				}
			}
		}(i)
	}
	wg.Wait()

	store.mu.Lock()
	n := len(store.entries)
	store.mu.Unlock()
	if n > streamTokenMax {
		t.Fatalf("store exceeded cap: %d > %d", n, streamTokenMax)
	}
	if n == 0 {
		t.Fatal("expected at least one live token")
	}

	// Concurrent resolve of every issued token must be race-free.
	for _, tok := range issued {
		wg.Add(1)
		go func(tk string) {
			defer wg.Done()
			_, _ = store.lookup(tk)
		}(tok)
	}
	wg.Wait()
}
