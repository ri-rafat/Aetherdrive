// live.go — thread-safe in-memory tracker of currently-active public
// downloads. Zero DB overhead: the owner's dashboard reads this map to show
// "N downloading now" pills. Expired entries are swept lazily.
package shares

import "sync"

// LiveTracker counts concurrent active downloads per share id.
type LiveTracker struct {
	mu      sync.Mutex
	active  map[string]int64
	unlocks map[string]unlockEntry
}

type unlockEntry struct {
	expiresAt int64 // unix seconds
}

// NewLiveTracker creates the tracker.
func NewLiveTracker() *LiveTracker {
	return &LiveTracker{active: map[string]int64{}, unlocks: map[string]unlockEntry{}}
}

// StartDownload marks one download as in-flight; pair with FinishDownload
// via defer so the counter can never leak.
func (t *LiveTracker) StartDownload(shareID string) {
	t.mu.Lock()
	t.active[shareID]++
	t.mu.Unlock()
}

// FinishDownload decrements the in-flight counter for one share.
func (t *LiveTracker) FinishDownload(shareID string) {
	t.mu.Lock()
	if n := t.active[shareID]; n > 1 {
		t.active[shareID] = n - 1
	} else {
		delete(t.active, shareID)
	}
	t.mu.Unlock()
}

// ActiveDownloads returns the live counter for one share (0 when idle).
func (t *LiveTracker) ActiveDownloads(shareID string) int {
	t.mu.Lock()
	n := t.active[shareID]
	t.mu.Unlock()
	return int(n)
}

// IssueUnlock registers a 24h unlock cookie token for a share.
func (t *LiveTracker) IssueUnlock(cookie, shareID string, ttlSecs int64) {
	t.mu.Lock()
	now := nowUnix()
	// Lazy sweep of expired entries keeps the map bounded.
	for k, v := range t.unlocks {
		if v.expiresAt < now {
			delete(t.unlocks, k)
		}
	}
	t.unlocks[cookie] = unlockEntry{expiresAt: now + ttlSecs}
	t.mu.Unlock()
}

// ValidateUnlock reports whether the cookie token is valid and unexpired.
func (t *LiveTracker) ValidateUnlock(cookie, shareID string) bool {
	t.mu.Lock()
	e, ok := t.unlocks[cookie]
	t.mu.Unlock()
	return ok && e.expiresAt > nowUnix() && shareID != ""
}

func nowUnix() int64 { return timeNow().Unix() }
