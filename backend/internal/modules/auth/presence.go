// presence.go — Phase 6A lightweight live online users tracker.
// Every authenticated request calls Touch: a thread-safe in-memory map is
// updated immediately (zero DB write per request), while users.last_seen_at
// is flushed to SQLite at most once every 60 seconds per user.
package auth

import (
	"strings"
	"sync"
	"time"
)

// OnlineWindow is how recently a user must have been seen to count online.
const OnlineWindow = 3 * time.Minute

// flushInterval throttles the users.last_seen_at DB write per user.
const flushInterval = 60 * time.Second

// PresenceInfo is the in-memory snapshot for one user.
type PresenceInfo struct {
	LastSeen    time.Time `json:"last_seen"`
	IPAddress   string    `json:"ip_address"`
	DeviceLabel string    `json:"device_label"`
}

type presenceEntry struct {
	lastSeen    time.Time
	ip          string
	device      string
	lastFlushed time.Time
}

// Presence tracks live sessions in RAM with a throttled DB flush callback.
type Presence struct {
	mu      sync.Mutex
	entries map[string]*presenceEntry
	flush   func(userID, nowRFC3339 string) // nil-safe when unset
}

// NewPresence builds the tracker. flush stamps users.last_seen_at (may nil).
func NewPresence(flush func(userID, nowRFC3339 string)) *Presence {
	return &Presence{entries: map[string]*presenceEntry{}, flush: flush}
}

// Touch records one authenticated request: instant RAM update, DB flush at
// most once per flushInterval per user.
func (p *Presence) Touch(userID, ip, userAgent string) {
	if p == nil || userID == "" {
		return
	}
	now := time.Now()
	device := DeviceLabel(userAgent)

	p.mu.Lock()
	e := p.entries[userID]
	if e == nil {
		e = &presenceEntry{}
		p.entries[userID] = e
	}
	e.lastSeen = now
	e.ip = ip
	e.device = device
	shouldFlush := now.Sub(e.lastFlushed) >= flushInterval
	if shouldFlush {
		e.lastFlushed = now
	}
	p.mu.Unlock()

	if shouldFlush && p.flush != nil {
		p.flush(userID, now.UTC().Format(time.RFC3339))
	}
}

// Snapshot returns the current in-memory presence for all known users.
func (p *Presence) Snapshot() map[string]PresenceInfo {
	out := map[string]PresenceInfo{}
	if p == nil {
		return out
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for id, e := range p.entries {
		out[id] = PresenceInfo{LastSeen: e.lastSeen, IPAddress: e.ip, DeviceLabel: e.device}
	}
	return out
}

// IsOnline reports whether a user was seen within the online window.
func (p *Presence) IsOnline(userID string) bool {
	info, ok := p.Snapshot()[userID]
	return ok && time.Since(info.LastSeen) <= OnlineWindow
}

// DeviceLabel derives a short human device label from a user agent string.
func DeviceLabel(ua string) string {
	u := strings.ToLower(ua)
	switch {
	case u == "":
		return "Unknown device"
	case strings.Contains(u, "edg/"):
		return browserOS(u, "Edge")
	case strings.Contains(u, "chrome/"):
		return browserOS(u, "Chrome")
	case strings.Contains(u, "firefox/"):
		return browserOS(u, "Firefox")
	case strings.Contains(u, "safari/") && !strings.Contains(u, "chrome/"):
		return browserOS(u, "Safari")
	default:
		return "Web client"
	}
}

func browserOS(u, browser string) string {
	switch {
	case strings.Contains(u, "windows"):
		return browser + " on Windows"
	case strings.Contains(u, "iphone"):
		return browser + " on iPhone"
	case strings.Contains(u, "ipad"):
		return browser + " on iPad"
	case strings.Contains(u, "android"):
		return browser + " on Android"
	case strings.Contains(u, "mac os x") || strings.Contains(u, "macintosh"):
		return browser + " on macOS"
	case strings.Contains(u, "linux"):
		return browser + " on Linux"
	default:
		return browser
	}
}
