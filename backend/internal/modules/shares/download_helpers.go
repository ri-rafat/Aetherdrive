// download_helpers.go — Phase 7 extraction of helper functions from
// service_download.go to keep both files under the 300-line budget.
package shares

import (
	"path"
	"strconv"
	"strings"
)

// contentTypeFor picks the served MIME type.
func contentTypeFor(meta *FileMeta) string {
	if meta.MimeType != "" {
		return meta.MimeType
	}
	return "application/octet-stream"
}

// isDangerousType reports HTML/SVG/JS types that must never render inline.
func isDangerousType(ct, name string) bool {
	if strings.HasPrefix(ct, "text/html") || strings.EqualFold(ct, "image/svg+xml") {
		return true
	}
	ext := strings.ToLower(path.Ext(name))
	return ext == ".html" || ext == ".htm" || ext == ".svg" || ext == ".js" || ext == ".mjs"
}

// contentDisposition builds the safe header value.
func contentDisposition(disposition, name string) string {
	safe := strings.NewReplacer("\"", "", "\r", "", "\n", "").Replace(name)
	return disposition + `; filename="` + safe + `"`
}

func sanitizeZipName(name string) string {
	clean := path.Clean("/" + strings.ReplaceAll(name, `\`, "/"))
	clean = strings.TrimPrefix(clean, "/")
	if clean == "" || clean == "." {
		return "share"
	}
	return clean
}

func uniqueZIPName(name string, used map[string]bool) string {
	if !used[name] {
		used[name] = true
		return name
	}
	ext := path.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for i := 2; i < 1000; i++ {
		cand := stem + " (" + strconv.Itoa(i) + ")" + ext
		if !used[cand] {
			used[cand] = true
			return cand
		}
	}
	used[name+"-dup"] = true
	return name + "-dup"
}