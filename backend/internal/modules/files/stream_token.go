// Files module — Phase 9B signed ephemeral stream tokens.
// A lightweight in-memory map (15-minute TTL, max 200 active) issues a
// cryptographic 32-byte URL-safe token scoped strictly to ONE file. The
// unauthenticated /api/v1/media/stream/{token}/{filename} route streams the
// decrypted blob through the zero-RAM cryptostream ReadSeeker +
// http.ServeContent (full HTTP 206 support) so external players download
// nothing on the server.
package files

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/response"
)

const (
	streamTokenTTL = 15 * time.Minute
	streamTokenMax = 200
)

type streamTokenEntry struct {
	fileID    string
	userID    string
	filename  string
	expiresAt time.Time
}

type streamTokenStore struct {
	mu      sync.Mutex
	entries map[string]streamTokenEntry
}

var streamTokens = &streamTokenStore{entries: map[string]streamTokenEntry{}}

func (s *streamTokenStore) issue(fileID, userID, filename string) (string, time.Time, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", time.Time{}, err
	}
	tok := base64.RawURLEncoding.EncodeToString(raw)
	now := time.Now()
	exp := now.Add(streamTokenTTL)
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, v := range s.entries {
		if now.After(v.expiresAt) {
			delete(s.entries, k)
		}
	}
	for len(s.entries) >= streamTokenMax {
		var oldestKey string
		var oldest time.Time
		for k, v := range s.entries {
			if oldestKey == "" || v.expiresAt.Before(oldest) {
				oldestKey, oldest = k, v.expiresAt
			}
		}
		if oldestKey == "" {
			break
		}
		delete(s.entries, oldestKey)
	}
	s.entries[tok] = streamTokenEntry{
		fileID: fileID, userID: userID, filename: filename, expiresAt: exp,
	}
	return tok, exp, nil
}

func (s *streamTokenStore) lookup(tok string) (streamTokenEntry, bool) {
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.entries[tok]
	if !ok {
		return e, false
	}
	if now.After(e.expiresAt) {
		delete(s.entries, tok)
		return e, false
	}
	return e, true
}

// StreamTokenPayload is the POST /api/v1/files/{id}/stream-token response.
type StreamTokenPayload struct {
	StreamPath string `json:"stream_path"`
	ExpiresAt  string `json:"expires_at"`
	ExpiresIn  int    `json:"expires_in"`
}

// IssueStreamToken verifies the caller owns a live non-folder file and mints
// a 15-minute single-file stream token.
func (s *Service) IssueStreamToken(ctx context.Context, user *authctx.User, id string) (*StreamTokenPayload, error) {
	f, err := s.mustGet(ctx, user.ID, id)
	if err != nil {
		return nil, err
	}
	if f.IsFolder {
		return nil, apierr.BadRequest("bad_request", "cannot stream a folder")
	}
	if f.TrashedAt != nil {
		return nil, apierr.Conflict("already_trashed", "item is in the trash — restore it first")
	}
	tok, exp, terr := streamTokens.issue(f.ID, user.ID, f.Name)
	if terr != nil {
		return nil, apierr.Internal(terr)
	}
	return &StreamTokenPayload{
		StreamPath: "/api/v1/media/stream/" + tok + "/" + url.PathEscape(f.Name),
		ExpiresAt:  exp.UTC().Format(time.RFC3339),
		ExpiresIn:  int(streamTokenTTL.Seconds()),
	}, nil
}

// ServeStreamToken serves one file to an unauthenticated caller holding a
// valid token. Range/206 + Accept-Ranges are handled by http.ServeContent.
func (s *Service) ServeStreamToken(w http.ResponseWriter, req *http.Request, token string) error {
	entry, ok := streamTokens.lookup(token)
	if !ok {
		return apierr.New(http.StatusUnauthorized, "invalid_stream_token", "stream link is invalid or expired")
	}
	f, err := s.repo.Get(req.Context(), entry.userID, entry.fileID)
	if err != nil {
		return apierr.Internal(err)
	}
	if f == nil || f.IsFolder || f.TrashedAt != nil {
		return apierr.NotFound("not_found", "file not found")
	}
	blob, err := os.Open(s.blobPath(entry.userID, f.StorageKey))
	if err != nil {
		if os.IsNotExist(err) {
			return apierr.NotFound("blob_missing", "stored file is missing from disk")
		}
		return apierr.Internal(err)
	}
	defer blob.Close()
	defer adviseStream(blob)()

	reader, rerr := s.openDecoder(blob, f)
	if rerr != nil {
		return apierr.New(500, "decryption_failed", "encrypted file failed integrity verification")
	}
	modTime := time.Now()
	if fi, statErr := blob.Stat(); statErr == nil {
		modTime = fi.ModTime()
	}
	contentType := f.MimeType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("Content-Disposition", contentDisposition("attachment", f.Name))
	if isExecutableType(contentType, f.Name) {
		w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	}
	if f.SHA256 != "" {
		w.Header().Set("X-Content-SHA256", f.SHA256)
	}
	http.ServeContent(w, req, f.Name, modTime, reader)
	return nil
}

// StreamToken handles POST /api/v1/files/{id}/stream-token (RequireAuth).
func (h *Handler) StreamToken(w http.ResponseWriter, req *http.Request) {
	user := mustUser(req)
	out, err := h.svc.IssueStreamToken(req.Context(), user, req.PathValue("id"))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, out)
}

// PublicStream handles GET /api/v1/media/stream/{token}/{filename}.
func (h *Handler) PublicStream(w http.ResponseWriter, req *http.Request) {
	if err := h.svc.ServeStreamToken(w, req, req.PathValue("token")); err != nil {
		apierr.Write(w, err)
	}
}
