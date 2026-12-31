// Shares module entity + payload types (Phase 5A). The Share row mirrors
// the `shares` table; PasswordHash is internal (json:"-") and never leaves
// the server. File metadata is joined at query time from the files table.
package shares

import "time"

// Share is one row of the shares table (public link or internal grant).
type Share struct {
	ID            string  `json:"id"`
	FileID        string  `json:"-"`
	OwnerID       string  `json:"-"`
	ShareType     string  `json:"share_type"` // public | user | group
	Token         *string `json:"token,omitempty"`
	TargetUserID  *string `json:"-"`
	TargetGroup   *string `json:"-"`
	Permission    string  `json:"permission"` // view | download | edit | upload_only
	Label         string  `json:"label"`
	Note          string  `json:"note"`
	ExpiresAt     *string `json:"expires_at"`
	MaxDownloads  int     `json:"max_downloads"`
	DownloadCount int     `json:"download_count"`
	ViewCount     int     `json:"view_count"`
	TotalBytes    int64   `json:"total_bytes_served"`
	LastAccessed  *string `json:"last_accessed_at"`
	IsActive      bool    `json:"is_active"`
	CreatedAt     string  `json:"created_at"`
	// Phase 9C: per-share after-download note shown on the public page.
	AfterDownloadEnabled bool   `json:"after_download_enabled"`
	AfterDownloadNote    string `json:"after_download_note"`

	// Internal-only columns (never serialized).
	PasswordHash string `json:"-"`

	// Joined display metadata (filled by the repo queries).
	FileName    string `json:"file_name"`
	IsFolder    bool   `json:"is_folder"`
	FileSize    int64  `json:"size_bytes"`
	FileMime    string `json:"mime_type"`
	FileTrashed bool   `json:"-"`
	OwnerName   string `json:"owner_name,omitempty"`
	TargetName  string `json:"target_name,omitempty"` // user display name or group name
	HasPassword bool   `json:"has_password"`
	URLPath     string `json:"url_path,omitempty"` // /s/{token} for public links

	// Live metrics (filled by the service layer).
	ActiveDownloads int `json:"active_downloads"`
	Remaining       int `json:"downloads_remaining"`
}

// ShareEvent is one row of the share_events analytics log.
type ShareEvent struct {
	ID        string `json:"-"`
	ShareID   string `json:"-"`
	EventType string `json:"event_type"` // view | download | upload
	FileName  string `json:"file_name"`
	Bytes     int64  `json:"bytes_transferred"`
	IPAddress string `json:"ip_address"`
	UserAgent string `json:"user_agent"`
	CreatedAt string `json:"created_at"`
}

// FileMeta is the encrypted-envelope metadata of the shared file row —
// needed to build a decrypting reader for public downloads.
type FileMeta struct {
	ID          string
	UserID      string
	Name        string
	IsFolder    bool
	StorageKey  string
	SizeBytes   int64
	MimeType    string
	TrashedAt   *string
	EncAlg      string
	EncKeyWrapp string
	EncNonce    string
	EncAAD      string
}

// Person is the minimal safe identity returned by share listings.
type Person struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
	Username    string `json:"username"`
}

// NowRFC3339 is the shared timestamp helper for the module.
func NowRFC3339() string { return time.Now().UTC().Format(time.RFC3339) }

// Expired reports whether the share carries a past expiry timestamp.
func (s *Share) Expired() bool {
	if s.ExpiresAt == nil {
		return false
	}
	t, err := time.Parse(time.RFC3339, *s.ExpiresAt)
	return err == nil && time.Now().After(t)
}

// DownloadsRemaining returns the remaining download budget (-1 unlimited).
func (s *Share) DownloadsRemaining() int {
	if s.MaxDownloads <= 0 {
		return -1
	}
	rem := s.MaxDownloads - s.DownloadCount
	if rem < 0 {
		return 0
	}
	return rem
}

// LimitReached reports whether the share exhausted its download budget.
func (s *Share) LimitReached() bool {
	return s.MaxDownloads > 0 && s.DownloadCount >= s.MaxDownloads
}
