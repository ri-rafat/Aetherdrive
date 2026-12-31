// Package storage centralises the canonical on-disk layout from
// architecture/01_SYSTEM_DESIGN.md: every user's blobs live under
// data/storage/users/{user_id}/. Phase 1 creates and removes these
// directories at user lifecycle events; Phase 2 writes blobs into them.
package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

// ulidPattern guards user IDs before they ever touch the filesystem —
// IDs are generated ULIDs, but defence in depth against path traversal.
var ulidPattern = regexp.MustCompile(`^[0-9A-HJKMNP-TV-Z]{26}$`)

// ValidUserID reports whether id is a well-formed ULID.
func ValidUserID(id string) bool { return ulidPattern.MatchString(id) }

// UsersRoot returns data/storage/users.
func UsersRoot(dataDir string) string {
	return filepath.Join(dataDir, "storage", "users")
}

// UserDir returns the blob directory for one user.
func UserDir(dataDir, userID string) string {
	return filepath.Join(UsersRoot(dataDir), userID)
}

// EnsureUserDir creates the user's blob directory (idempotent).
func EnsureUserDir(dataDir, userID string) error {
	if !ValidUserID(userID) {
		return fmt.Errorf("storage: invalid user id %q", userID)
	}
	if err := os.MkdirAll(UserDir(dataDir, userID), 0o755); err != nil {
		return fmt.Errorf("storage: create user dir: %w", err)
	}
	return nil
}

// RemoveUserDir deletes the user's blob directory. Missing directories are
// not an error. Only ever called after the DB row is gone (admin delete).
func RemoveUserDir(dataDir, userID string) error {
	if !ValidUserID(userID) {
		return fmt.Errorf("storage: invalid user id %q", userID)
	}
	if err := os.RemoveAll(UserDir(dataDir, userID)); err != nil {
		return fmt.Errorf("storage: remove user dir: %w", err)
	}
	return nil
}
