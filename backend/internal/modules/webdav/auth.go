// WebDAV Basic authentication (Phase 5B): HTTP Basic with username or
// email + password, reusing the auth module's lockout tracker and the
// 2-slot Argon2id concurrency semaphore via VerifyCredentials. A short-TTL
// (30s) in-memory cache keyed by SHA256(username:password:UpdatedAt) keeps
// sync clients firing 50 PROPFIND/GET/PUT per second from re-running
// Argon2id 50 times.
package webdav

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
	"time"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
)

// Authenticator is implemented by the auth module's service.
type Authenticator interface {
	FindUserForBasic(ctx context.Context, ident string) (*authctx.User, error)
	VerifyWebDAVCredentials(ctx context.Context, ident, password string) (*authctx.User, error)
}

const credCacheTTL = 30 * time.Second

type credEntry struct {
	user    *authctx.User
	userID  string
	expires time.Time
}

// CredAuth authenticates WebDAV requests with a verified-credential cache.
type CredAuth struct {
	svc   Authenticator
	mu    sync.Mutex
	cache map[string]credEntry
}

// NewCredAuth builds the authenticator.
func NewCredAuth(svc Authenticator) *CredAuth {
	return &CredAuth{svc: svc, cache: map[string]credEntry{}}
}

const webdavRealm = "AetherDrive WebDAV"

// challenge writes the 401 + WWW-Authenticate response.
func challenge(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Basic realm="`+webdavRealm+`"`)
	apierr.Write(w, apierr.Unauthorized("unauthorized", "WebDAV authentication required"))
}

// Authenticate resolves the request user or writes a 401 challenge.
func (a *CredAuth) Authenticate(w http.ResponseWriter, req *http.Request) (*authctx.User, bool) {
	header := req.Header.Get("Authorization")
	if !strings.HasPrefix(strings.ToLower(header), "basic ") {
		challenge(w)
		return nil, false
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(header[6:]))
	if err != nil {
		challenge(w)
		return nil, false
	}
	ident, password, ok := strings.Cut(string(raw), ":")
	if !ok || strings.TrimSpace(ident) == "" {
		challenge(w)
		return nil, false
	}
	user, ok := a.authenticate(req.Context(), ident, password)
	if !ok {
		// Surface the underlying account-state error (locked/disabled).
		challenge(w)
		return nil, false
	}
	return user, true
}

func (a *CredAuth) authenticate(ctx context.Context, ident, password string) (*authctx.User, bool) {
	lookup, err := a.svc.FindUserForBasic(ctx, ident)
	if err != nil || lookup == nil {
		// Still run the verifier so unknown identities hit the lockout path.
		if _, verr := a.svc.VerifyWebDAVCredentials(ctx, ident, password); verr != nil {
			return nil, false
		}
		return nil, false
	}
	key := cacheKey(ident, password, lookup.UpdatedAt)
	a.mu.Lock()
	entry, hit := a.cache[key]
	a.mu.Unlock()
	if hit && time.Now().Before(entry.expires) && entry.user.IsActive && entry.user.IsApproved {
		return entry.user, true
	}
	user, err := a.svc.VerifyWebDAVCredentials(ctx, ident, password)
	if err != nil || user == nil {
		return nil, false
	}
	if !user.IsActive || !user.IsApproved {
		return nil, false
	}
	a.mu.Lock()
	a.cache[key] = credEntry{user: user, userID: lookup.ID, expires: time.Now().Add(credCacheTTL)}
	if len(a.cache) > 512 { // bounded: drop everything when oversized
		a.cache = map[string]credEntry{}
	}
	a.mu.Unlock()
	return user, true
}

// InvalidateUser drops every cached credential for one user (Phase 11C:
// app-password revocation takes effect immediately).
func (a *CredAuth) InvalidateUser(userID string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for k, e := range a.cache {
		if e.userID == userID {
			delete(a.cache, k)
		}
	}
}

// cacheKey is SHA256(username:password:UpdatedAt) — a password change or
// row update invalidates every cached entry for that identity.
func cacheKey(ident, password, updatedAt string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(ident)) + ":" + password + ":" + updatedAt))
	return hex.EncodeToString(sum[:])
}

// constantTimeEqual is kept for future token comparisons.
func constantTimeEqual(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
