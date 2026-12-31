// Files repository, part 2: filtered listing, scope summary, breadcrumbs,
// and FTS5 filename search. The WHERE builder is shared by List and
// Summary so the footer aggregate always matches the visible rows.
package files

import (
	"context"
	"strings"
	"time"
)

// typeClause maps the UI type filter to a SQL fragment + args.
func typeClause(t string) (string, []interface{}) {
	switch t {
	case "folder":
		return " AND is_folder = 1", nil
	case "image":
		return " AND is_folder = 0 AND mime_type LIKE 'image/%'", nil
	case "video":
		return " AND is_folder = 0 AND mime_type LIKE 'video/%'", nil
	case "audio":
		return " AND is_folder = 0 AND mime_type LIKE 'audio/%'", nil
	case "document":
		return ` AND is_folder = 0 AND (mime_type LIKE 'text/%' OR mime_type = 'application/pdf'
			OR mime_type LIKE 'application/msword' OR mime_type LIKE 'application/vnd.%'
			OR mime_type LIKE 'application/vnd.oasis.opendocument.%' OR mime_type = 'application/rtf'
			OR mime_type = 'application/json' OR mime_type = 'application/x-yaml')`, nil
	case "archive":
		return ` AND is_folder = 0 AND (mime_type LIKE 'application/zip' OR mime_type = 'application/x-tar'
			OR mime_type = 'application/gzip' OR mime_type = 'application/x-7z-compressed'
			OR mime_type = 'application/vnd.rar' OR mime_type = 'application/x-bzip2'
			OR mime_type = 'application/x-xz' OR mime_type = 'application/java-archive')`, nil
	default:
		return "", nil
	}
}

// modifiedClause maps today/7d/30d to an updated_at lower bound.
func modifiedClause(m string) (string, []interface{}) {
	var since time.Time
	switch m {
	case "today":
		now := time.Now().UTC()
		since = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	case "7d":
		since = time.Now().UTC().Add(-7 * 24 * time.Hour)
	case "30d":
		since = time.Now().UTC().Add(-30 * 24 * time.Hour)
	default:
		return "", nil
	}
	return " AND updated_at >= ?", []interface{}{since.Format(time.RFC3339)}
}

// buildWhere assembles the shared WHERE fragment (without the leading
// table alias — fragments alias-agnostic for single-table use).
func buildWhere(q ListQuery, alias string) (string, []interface{}) {
	p := alias + "."
	var b strings.Builder
	args := []interface{}{}
	add := func(frag string, a ...interface{}) {
		b.WriteString(" AND ")
		b.WriteString(frag)
		args = append(args, a...)
	}

	b.WriteString("WHERE " + p + "user_id = ?")
	args = append(args, q.UserID)

	switch q.View {
	case "trash":
		add(p + "trashed_at IS NOT NULL")
	case "recent", "favorites":
		add(p + "trashed_at IS NULL")
		if q.View == "favorites" {
			add(p + "is_starred = 1")
		}
	default: // all
		add(p + "trashed_at IS NULL")
		if q.ParentID == nil {
			add(p + "parent_id IS NULL")
		} else {
			add(p+"parent_id = ?", *q.ParentID)
		}
	}

	if frag, a := typeClause(q.Type); frag != "" {
		add(strings.TrimPrefix(frag, " AND "), a...)
	}
	if frag, a := modifiedClause(q.Modified); frag != "" {
		add(strings.TrimPrefix(frag, " AND "), a...)
	}
	if q.TagID != "" {
		add(p+"id IN (SELECT file_id FROM file_tags WHERE tag_id = ?)", q.TagID)
	}
	if q.Search != "" {
		if expr, ok := searchExpr(q.Search); ok {
			add(p+"rowid IN (SELECT rowid FROM files_fts WHERE files_fts MATCH ? AND user_id = ?)",
				expr, q.UserID)
		} else {
			add(p+"name LIKE ? ESCAPE '\\'", likeEscape(q.Search))
		}
	}
	return b.String(), args
}

// searchExpr builds a safe FTS5 MATCH expression from the raw query: only
// pure [a-z0-9_] tokens survive (the unicode61 tokenizer's own word chars),
// each becomes a prefix term, AND-joined. ok=false means "fall back to
// LIKE" (query had no usable tokens). Sanitisation makes injection and
// syntax errors impossible.
func searchExpr(raw string) (string, bool) {
	tokens := splitTokens(raw)
	if len(tokens) == 0 {
		return "", false
	}
	parts := make([]string, 0, len(tokens))
	for _, t := range tokens {
		parts = append(parts, t+"*")
	}
	return strings.Join(parts, " AND "), true
}

// splitTokens extracts lowercase word tokens of safe FTS characters.
func splitTokens(raw string) []string {
	out := make([]string, 0, 8)
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	for _, r := range strings.ToLower(raw) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' {
			cur.WriteRune(r)
			continue
		}
		flush()
	}
	flush()
	if len(out) > 8 {
		out = out[:8]
	}
	return out
}

func likeEscape(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + r.Replace(s) + "%"
}

// sortClause maps sort/order to ORDER BY (folders always first).
func sortClause(sort, order string) string {
	key := "LOWER(name)"
	switch sort {
	case "size":
		key = "size_bytes"
	case "updated_at":
		key = "updated_at"
	}
	dir := "ASC"
	if strings.EqualFold(order, "desc") {
		dir = "DESC"
	}
	return "ORDER BY is_folder DESC, " + key + " " + dir + ", name ASC"
}

// List returns one page of files matching the query.
func (r *Repo) List(ctx context.Context, q ListQuery) ([]File, error) {
	where, args := buildWhere(q, "f")
	limit, offset := q.Limit, q.Offset
	if limit <= 0 || limit > 1000 {
		limit = 500
	}
	if offset < 0 {
		offset = 0
	}
	query := "SELECT " + strings.Join(fileColsAliased, ", ") +
		" FROM files f " + where + " " + sortClause(q.Sort, q.Order) + " LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	rows, err := r.Read.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]File, 0, limit)
	for rows.Next() {
		f, err := scanFile(func(dest ...interface{}) error { return rows.Scan(dest...) })
		if err != nil {
			return nil, err
		}
		out = append(out, *f)
	}
	return out, rows.Err()
}

// fileColsAliased is the explicit column list for the aliased List query
// (parent/original_parent COALESCEd so scanFile sees plain strings).
var fileColsAliased = []string{
	"f.id", "f.user_id", "COALESCE(f.parent_id,'')", "f.name", "f.is_folder",
	"f.storage_key", "f.size_bytes", "f.mime_type", "f.sha256", "f.is_starred",
	"f.trashed_at", "COALESCE(f.original_parent_id,'')", "f.created_at", "f.updated_at",
	"f.enc_alg", "f.enc_key_wrapped", "f.enc_nonce_prefix", "f.enc_aad",
}

// Summary aggregates the same scope as List (footer row).
func (r *Repo) Summary(ctx context.Context, q ListQuery) (Summary, error) {
	where, args := buildWhere(q, "f")
	var s Summary
	query := `SELECT COUNT(CASE WHEN f.is_folder = 1 THEN 1 END),
		COUNT(CASE WHEN f.is_folder = 0 THEN 1 END),
		COALESCE(SUM(f.size_bytes), 0)
		FROM files f ` + where
	err := r.Read.QueryRowContext(ctx, query, args...).Scan(&s.FolderCount, &s.FileCount, &s.TotalBytes)
	return s, err
}

// Breadcrumbs walks the parent chain of parentID, root first (capped at 64).
func (r *Repo) Breadcrumbs(ctx context.Context, userID string, parentID *string) ([]BreadcrumbCrumb, error) {
	out := make([]BreadcrumbCrumb, 0, 4)
	cur := parentID
	for i := 0; cur != nil && i < 64; i++ {
		f, err := r.Get(ctx, userID, *cur)
		if err != nil || f == nil || f.IsFolder == false {
			break
		}
		out = append(out, BreadcrumbCrumb{ID: f.ID, Name: f.Name})
		cur = f.ParentID
	}
	// reverse into root → current order
	for l, rr := 0, len(out)-1; l < rr; l, rr = l+1, rr-1 {
		out[l], out[rr] = out[rr], out[l]
	}
	return out, nil
}
