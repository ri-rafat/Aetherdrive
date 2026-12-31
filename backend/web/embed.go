// Package web embeds the compiled React frontend and serves it as an SPA
// with clean fallback routing: real assets are served from the embedded FS,
// every other non-/api path returns index.html so client-side routing works.
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// BuildTime is stamped by the Go linker at build time:
//
//	-ldflags "-X aetherdrive/web.BuildTime=<UTC RFC3339>"
//
// It MUST stay a constant string initializer (no runtime expression) so the
// linker-set value is not overwritten by package init.
var BuildTime = "unknown"

//go:embed all:dist
var distFS embed.FS

// StaticAsset serves one embedded dist file with explicit headers. Used for
// /sw.js so the service worker always gets application/javascript + no-cache.
func StaticAsset(name, contentType string) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		data, err := fs.ReadFile(distFS, "dist/"+name)
		if err != nil {
			http.NotFound(w, req)
			return
		}
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Service-Worker-Allowed", "/")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	}
}

// Handler returns an http.Handler for the embedded SPA.
func Handler() (http.Handler, error) {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		return nil, err
	}
	fileServer := http.FileServerFS(sub)
	index, err := fs.ReadFile(sub, "index.html")
	if err != nil {
		return nil, err
	}

	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		p := path.Clean("/" + strings.TrimPrefix(req.URL.Path, "/"))
		if p != "/" && p != "/index.html" {
			// Serve the real file when it exists (js/css/images/fonts).
			if f, err := sub.Open(strings.TrimPrefix(p, "/")); err == nil {
				f.Close()
				fileServer.ServeHTTP(w, req)
				return
			}
		}
		// SPA shell (root, /index.html, and client-side routes): never cache
		// so browsers pick up new asset hashes after every deploy.
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(index)
	}), nil
}
