// Phase 11C: in-memory single-use 2FA login challenges. Bounded (max 500
// entries), 5-minute TTL, max 5 attempts each, cleared on success. Zero DB
// bloat and zero persistence of half-authenticated sessions.
package auth

import (
	"sync"
	"time"

	"aetherdrive/internal/pkg/idgen"
)

const (
	challengeTTL     = 5 * time.Minute
	maxChallenges    = 500
	maxChallengeTry  = 5
)

type challengeEntry struct {
	userID   string
	expires  time.Time
	attempts int
}

type challengeStore struct {
	mu      sync.Mutex
	entries map[string]*challengeEntry
}

func newChallengeStore() *challengeStore {
	return &challengeStore{entries: map[string]*challengeEntry{}}
}

func (c *challengeStore) pruneLocked(now time.Time) {
	for k, e := range c.entries {
		if now.After(e.expires) || e.attempts >= maxChallengeTry {
			delete(c.entries, k)
		}
	}
}

// Create mints a fresh cryptographic challenge token for userID.
func (c *challengeStore) Create(userID string) (string, error) {
	token, err := idgen.NewBase64URLToken(32)
	if err != nil {
		return "", err
	}
	now := time.Now()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.pruneLocked(now)
	if len(c.entries) >= maxChallenges {
		// Bounded memory: drop the whole map rather than grow without limit.
		c.entries = map[string]*challengeEntry{}
	}
	c.entries[token] = &challengeEntry{userID: userID, expires: now.Add(challengeTTL)}
	return token, nil
}

// Peek returns the user behind a valid challenge without consuming it.
func (c *challengeStore) Peek(token string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[token]
	if !ok || time.Now().After(e.expires) || e.attempts >= maxChallengeTry {
		delete(c.entries, token)
		return "", false
	}
	return e.userID, true
}

// FailAttempt records a wrong code; the challenge dies after 5 failures.
func (c *challengeStore) FailAttempt(token string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[token]
	if !ok {
		return
	}
	e.attempts++
	if e.attempts >= maxChallengeTry {
		delete(c.entries, token)
	}
}

// Consume deletes a challenge after successful verification.
func (c *challengeStore) Consume(token string) {
	c.mu.Lock()
	delete(c.entries, token)
	c.mu.Unlock()
}
