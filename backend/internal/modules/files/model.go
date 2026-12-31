// Files module entity + payload types. The File row mirrors the `files`
// table; StorageKey is internal (json:"-") — API clients never see disk
// paths, and the filesystem only ever stores ULID-named blobs.
package files

import "aetherdrive/internal/pkg/entity"

// File is one row of the files table (folder or file).
type File struct {
	ID               string          `json:"id"`
	UserID           string          `json:"-"`
	ParentID         *string         `json:"parent_id"`
	Name             string          `json:"name"`
	IsFolder         bool            `json:"is_folder"`
	StorageKey       string          `json:"-"`
	SizeBytes        int64           `json:"size_bytes"`
	MimeType         string          `json:"mime_type"`
	SHA256           string          `json:"sha256,omitempty"`
	IsStarred        bool            `json:"is_starred"`
	TrashedAt        *string         `json:"trashed_at"`
	OriginalParentID *string         `json:"-"`
	CreatedAt        string          `json:"created_at"`
	UpdatedAt        string          `json:"updated_at"`
	Tags             []entity.TagRef `json:"tags,omitempty"`
	// Phase 4C encryption-at-rest metadata (never exposed to API clients).
	EncAlg         string `json:"-"`
	EncKeyWrapped  string `json:"-"`
	EncNoncePrefix string `json:"-"`
	EncAAD         string `json:"-"`
}

// TreeNode is one node of the lightweight sidebar folder tree.
type TreeNode struct {
	ID          string     `json:"id"`
	ParentID    *string    `json:"parent_id"`
	Name        string     `json:"name"`
	HasChildren bool       `json:"has_children"`
	Children    []TreeNode `json:"children"`
}

// BreadcrumbCrumb is one hop of the explorer path (root → current).
type BreadcrumbCrumb struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Summary is the table-footer aggregate for the current listing scope.
type Summary struct {
	FolderCount int   `json:"folder_count"`
	FileCount   int   `json:"file_count"`
	TotalBytes  int64 `json:"total_bytes"`
}

// ListQuery carries every GET /files filter, already normalised by the
// service layer (no raw client strings reach SQL).
type ListQuery struct {
	UserID   string
	ParentID *string // nil = root (view=all) or unscoped (recent/favorites/trash)
	View     string  // all | recent | favorites | trash
	Type     string  // folder | image | video | audio | document | archive | ""
	Modified string  // today | 7d | 30d | ""
	TagID    string  // "" = no tag filter
	Search   string  // raw q (service sanitises into an FTS5 expression)
	Sort     string  // name | size | updated_at
	Order    string  // asc | desc
	Limit    int
	Offset   int
}

// ListPayload is the GET /files response body.
type ListPayload struct {
	Items       []File            `json:"items"`
	Breadcrumbs []BreadcrumbCrumb `json:"breadcrumbs"`
	Summary     Summary           `json:"summary"`
	TrashCount  int               `json:"trash_count"`
}
