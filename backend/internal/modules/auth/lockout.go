// Per-account brute-force lockout (Phase 4A): lightweight thread-safe
// in-memory tracker keyed by lowercase login identifier. Consecutive
// failures >= login_max_attempts lock the identifier for
// login_lockout_minutes; success resets immediately. A lazy sweep inside
// every operation keeps RAM bounded (no background goroutine).
package auth

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

type lockEntry struct {
	fails       int
	lockedUntil time.Time
	lastSeen    time.Time
}

type lockoutTracker struct {
	mu          sync.Mutex
	entries     map[string]*lockEntry
	lastCleanup time.Time
}

func newLockoutTracker() *lockoutTracker {
	return &lockoutTracker{entries: make(map[string]*lockEntry), lastCleanup: time.Now()}
}

func lockKey(id string) string { return strings.ToLower(strings.TrimSpace(id)) }

// sweep drops expired locks and stale counters (called with mu held).
func (t *lockoutTracker) sweepLocked(now time.Time) {
	if now.Sub(t.lastCleanup) < time.Minute {
		return
	}
	t.lastCleanup = now
	for k, e := range t.entries {
		if !e.lockedUntil.IsZero() && now.After(e.lockedUntil) {
			delete(t.entries, k)
			continue
		}
		if now.Sub(e.lastSeen) > 2*time.Hour {
			delete(t.entries, k)
		}
	}
}

// CheckLocked reports remaining lock seconds for id (0 = not locked).
func (t *lockoutTracker) CheckLocked(id string, maxAttempts, lockoutMins int) int {
	if maxAttempts <= 0 || t == nil {
		return 0
	}
	now := time.Now()
	t.mu.Lock()
	defer t.mu.Unlock()
	t.sweepLocked(now)
	e := t.entries[lockKey(id)]
	if e == nil || e.lockedUntil.IsZero() {
		return 0
	}
	if now.After(e.lockedUntil) {
		delete(t.entries, lockKey(id))
		return 0
	}
	secs := int(e.lockedUntil.Sub(now).Seconds())
	if secs < 1 {
		secs = 1
	}
	return secs
}

// RecordFailure counts one failed login; returns lock remaining seconds
// when this failure reaches the threshold (0 = still allowed to retry).
func (t *lockoutTracker) RecordFailure(id string, maxAttempts, lockoutMins int) int {
	if maxAttempts <= 0 || t == nil {
		return 0
	}
	now := time.Now()
	t.mu.Lock()
	defer t.mu.Unlock()
	t.sweepLocked(now)
	key := lockKey(id)
	e := t.entries[key]
	if e == nil {
		e = &lockEntry{}
		t.entries[key] = e
	}
	if !e.lockedUntil.IsZero() && now.Before(e.lockedUntil) {
		return int(e.lockedUntil.Sub(now).Seconds()) + 1
	}
	e.fails++
	e.lastSeen = now
	if e.fails >= maxAttempts {
		if lockoutMins < 1 {
			lockoutMins = 15
		}
		e.lockedUntil = now.Add(time.Duration(lockoutMins) * time.Minute)
		return lockoutMins * 60
	}
	return 0
}

// RecordSuccess clears the failure counter immediately.
func (t *lockoutTracker) RecordSuccess(id string) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.entries, lockKey(id))
}

func lockedMessage(retrySecs int) string {
	return fmt.Sprintf("too many failed sign-in attempts — account locked, try again in %d seconds", retrySecs)
}
