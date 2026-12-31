// Download header helpers, split from download.go (300-line budget):
// inline-safety detection and RFC 5987 Content-Disposition building.
package files

import (
	"net/http"
	"path"
	"strings"
)

// isExecutableType reports whether a file could execute script if rendered
// inline in a browser (HTML, XHTML, SVG, JavaScript).
func isExecutableType(contentType, name string) bool {
	ct := strings.ToLower(strings.TrimSpace(contentType))
	if i := strings.IndexByte(ct, ';'); i >= 0 {
		ct = strings.TrimSpace(ct[:i])
	}
	switch ct {
	case "text/html", "application/xhtml+xml", "image/svg+xml",
		"application/javascript", "text/javascript", "application/ecmascript":
		return true
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".html", ".htm", ".xhtml", ".svg", ".js", ".mjs":
		return true
	}
	return false
}

// applyPrivateCacheHeaders adds private revalidation + a strong ETag so
// repeated inline image/video seeks hit the browser cache cleanly.
func applyPrivateCacheHeaders(w http.ResponseWriter, f *File) {
	etag := f.SHA256
	if etag == "" {
		etag = f.ID
	}
	w.Header().Set("ETag", `"`+etag+`"`)
	w.Header().Set("Cache-Control", "private, max-age=0, must-revalidate")
}

// contentDisposition builds an RFC 5987-safe header (ASCII fallback +
// UTF-8 filename*).
func contentDisposition(kind, name string) string {
	ascii := make([]rune, 0, len(name))
	for _, r := range name {
		if r >= 0x20 && r < 0x7f && r != '"' && r != '\\' {
			ascii = append(ascii, r)
		} else {
			ascii = append(ascii, '_')
		}
	}
	fallback := string(ascii)
	if fallback == "" {
		fallback = "download"
	}
	escaped := strings.NewReplacer("%", "%25", "\r", "", "\n", "").Replace(name)
	return kind + `; filename="` + fallback + `"; filename*=UTF-8''` + escaped
}
