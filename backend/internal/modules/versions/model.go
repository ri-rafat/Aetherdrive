// Versions module entity types (Phase 5B): one archived snapshot row per
// file_versions record, plus the list/restore API payloads. The storage_key
// always names a separate ULID blob under data/storage/users/{user_id}/,
// carrying the ciphertext (or legacy plaintext) plus its full envelope.
package versions

import "aetherdrive/internal/modules/files"

// Version is one row of the file_versions table.
type Version struct {
	ID             string `json:"id"`
	FileID         string `json:"file_id"`
	UserID         string `json:"-"`
	VersionNum     int    `json:"version_num"`
	SizeBytes      int64  `json:"size_bytes"`
	MimeType       string `json:"mime_type"`
	SHA256         string `json:"sha256,omitempty"`
	CreatedBy      string `json:"created_by"`
	CreatedAt      string `json:"created_at"`
	StorageKey     string `json:"-"`
	EncAlg         string `json:"-"`
	EncKeyWrapped  string `json:"-"`
	EncNoncePrefix string `json:"-"`
	EncAAD         string `json:"-"`
}

// VersionsPayload is the GET /files/{id}/versions response body.
type VersionsPayload struct {
	File       *files.File `json:"current"`
	MaxPerFile int         `json:"max_versions_per_file"`
	Versions   []Version   `json:"versions"`
}

// RestorePayload is the POST .../restore response body.
type RestorePayload struct {
	Restored *files.File `json:"file"`
}
