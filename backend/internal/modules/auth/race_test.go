// race_test.go — Phase 7 race-safe tests for presence and lockout trackers.
// Proves: concurrent access to Presence.Touch, Presence.Snapshot,
// lockoutTracker.RecordFailure, and lockoutTracker.CheckLocked passes
// `go test -race` with zero data races.
package auth

import (
	"sync"
	"testing"
	"time"
)

func TestPresence_ConcurrentTouch(t *testing.T) {
	p := NewPresence(nil)
	var wg sync.WaitGroup

	// 50 goroutines concurrently touching the presence tracker.
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			userID := string(rune('A' + id%26))
			p.Touch(userID, "192.168.1.1", "Mozilla/5.0")
		}(i)
	}

	wg.Wait()

	// Snapshot should succeed without race.
	snapshot := p.Snapshot()
	if len(snapshot) == 0 {
		t.Error("expected non-empty presence snapshot")
	}
}

func TestPresence_ConcurrentSnapshot(t *testing.T) {
	p := NewPresence(nil)
	p.Touch("user1", "192.168.1.1", "Mozilla/5.0")
	p.Touch("user2", "192.168.1.2", "Mozilla/5.0")

	var wg sync.WaitGroup

	// 20 goroutines concurrently taking snapshots.
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = p.Snapshot()
			_ = p.IsOnline("user1")
		}()
	}

	wg.Wait()
}

func TestLockoutTracker_ConcurrentRecordFailure(t *testing.T) {
	tracker := newLockoutTracker()
	var wg sync.WaitGroup

	// 50 goroutines concurrently recording failures.
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			ident := string(rune('a' + id%26))
			tracker.RecordFailure(ident, 5, 15)
		}(i)
	}

	wg.Wait()
}

func TestLockoutTracker_ConcurrentCheckLocked(t *testing.T) {
	tracker := newLockoutTracker()
	tracker.RecordFailure("testuser", 5, 15)

	var wg sync.WaitGroup

	// 20 goroutines concurrently checking lock status.
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = tracker.CheckLocked("testuser", 5, 15)
		}()
	}

	wg.Wait()
}

func TestLockoutTracker_ConcurrentMixedOps(t *testing.T) {
	tracker := newLockoutTracker()
	var wg sync.WaitGroup

	// Mix of operations: record failures, check locked, record success.
	for i := 0; i < 30; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			ident := string(rune('a' + id%10))
			switch id % 3 {
			case 0:
				tracker.RecordFailure(ident, 5, 15)
			case 1:
				_ = tracker.CheckLocked(ident, 5, 15)
			case 2:
				tracker.RecordSuccess(ident)
			}
		}(i)
	}

	wg.Wait()
}

func TestPresence_ConcurrentFlush(t *testing.T) {
	var flushCount int
	var mu sync.Mutex

	p := NewPresence(func(userID, now string) {
		mu.Lock()
		flushCount++
		mu.Unlock()
	})

	var wg sync.WaitGroup

	// 50 goroutines touching presence (some will trigger flushes).
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			userID := string(rune('A' + id%26))
			p.Touch(userID, "192.168.1.1", "Mozilla/5.0")
		}(i)
	}

	wg.Wait()

	// Give flush callbacks time to execute.
	time.Sleep(10 * time.Millisecond)

	mu.Lock()
	count := flushCount
	mu.Unlock()

	// At least some flushes should have occurred.
	if count == 0 {
		t.Log("warning: no flush callbacks executed (may be expected if all touches were within flush interval)")
	}
}