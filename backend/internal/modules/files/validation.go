// Name validation + blob path helpers, split from service.go so every
// file stays within the 300-line budget (00_AI_RULES.md §1).
package files

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/idgen"
	"aetherdrive/internal/pkg/store"
)

// maxNameLen matches typical filesystem limits.
const maxNameLen = 255

// ValidateName rejects empty, over-long, control-character, and path-
// separator names. Raw names are display metadata only — storage always
// uses ULIDs — but separators would confuse breadcrumbs and ZIP paths.
// The Windows-filename rule is opt-in per instance and enforced by the
// callers that carry settings (files service and uploads init).
func ValidateName(name string) error {
	return validateName(name, false)
}

func validateName(name string, enforceWindows bool) error {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > maxNameLen {
		return apierr.BadRequest("bad_request", "name must be 1-255 characters")
	}
	if name == "." || name == ".." || strings.Contains(name, "..") {
		return apierr.BadRequest("bad_request", "invalid name")
	}
	if strings.ContainsAny(name, `/\`) {
		return apierr.BadRequest("bad_request", "name must not contain path separators")
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f {
			return apierr.BadRequest("bad_request", "name contains control characters")
		}
	}
	if enforceWindows {
		if err := ValidateWindowsName(name); err != nil {
			return err
		}
	}
	return nil
}

// ValidateWindowsName enforces the Windows-illegal filename rules:
// characters < > : " / \ | ? *, trailing dots/spaces, and reserved
// device names (CON, PRN, AUX, NUL, COM1-9, LPT1-9).
func ValidateWindowsName(name string) error {
	if strings.ContainsAny(name, `<>:"/\|?*`) {
		return apierr.BadRequest("INVALID_FILENAME",
			`filename must not contain the characters < > : " / \ | ? *`)
	}
	trimmed := strings.TrimRight(name, ". ")
	if trimmed != name {
		return apierr.BadRequest("INVALID_FILENAME",
			"filename must not end with a dot or space")
	}
	base := name
	if i := strings.LastIndexByte(base, '.'); i > 0 {
		base = base[:i]
	}
	upper := strings.ToUpper(base)
	for _, reserved := range []string{"CON", "PRN", "AUX", "NUL",
		"COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9",
		"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9"} {
		if upper == reserved {
			return apierr.BadRequest("INVALID_FILENAME",
				"filename must not use the reserved Windows device name "+reserved)
		}
	}
	return nil
}

func nowUTC() string { return time.Now().UTC().Format(time.RFC3339) }

func newID() (string, error) {
	id, err := idgen.NewULID()
	if err != nil {
		return "", apierr.Internal(err)
	}
	return id, nil
}

// userDir is the owner-scoped blob root: data/storage/users/{user_id}/.
func (s *Service) userDir(userID string) string {
	return filepath.Join(s.dataDir, "storage", "users", userID)
}

// blobPath resolves a storage_key under the user directory. Keys are always
// ULIDs produced server-side; the join is defensive against any stray value.
func (s *Service) blobPath(userID, storageKey string) string {
	clean := filepath.Clean("/" + storageKey)
	return filepath.Join(s.userDir(userID), clean)
}

// validateFileName applies name validation with the live Windows-filename
// setting (settings-aware variant of ValidateName).
func (s *Service) validateFileName(name string) error {
	enforce := true
	if s.settings != nil {
		if v, err := s.settings.BoolSetting(context.Background(), store.KeyEnforceWindowsNames); err == nil {
			enforce = v
		}
	}
	return validateName(name, enforce)
}
