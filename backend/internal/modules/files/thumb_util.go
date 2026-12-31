// Thumbnail cleanup, ownership helpers and magic-byte sniffing.
package files

import (
	"context"
	"os"
	"strings"
)

func (s *Service) removeThumb(id string) {
	if safeThumbID(id) {
		_ = os.Remove(s.thumbPath(id))
	}
}

func (s *Service) removeThumbs(ids []string) {
	for _, id := range ids {
		s.removeThumb(id)
	}
}

// RemoveThumbsForUser deletes every cached thumbnail for a user's files.
func (s *Service) RemoveThumbsForUser(ctx context.Context, userID string) {
	rows, err := s.readDB.QueryContext(ctx, "SELECT id FROM files WHERE user_id = ?", userID)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			s.removeThumb(id)
		}
	}
}

func safeThumbID(id string) bool {
	return id != "" && !strings.ContainsAny(id, `/\`) && !strings.Contains(id, "..")
}

func sniffThumbType(b []byte) string {
	if len(b) >= 12 && string(b[0:4]) == "RIFF" && string(b[8:12]) == "WEBP" {
		return "image/webp"
	}
	if len(b) >= 3 && b[0] == 0xFF && b[1] == 0xD8 && b[2] == 0xFF {
		return "image/jpeg"
	}
	if len(b) >= 4 && b[0] == 0x89 && b[1] == 0x50 && b[2] == 0x4E && b[3] == 0x47 {
		return "image/png"
	}
	return ""
}
