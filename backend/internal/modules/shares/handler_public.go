// handler_public.go — unauthenticated /api/v1/public/shares/{token}/*
// handlers: metadata (password-locked envelope until unlocked), Argon2id
// unlock with a scoped HttpOnly cookie, and 1-click download (single file,
// folder child, or whole-folder ZIP). Strictly scoped to the shared item.
package shares

import (
	"net/http"

	"aetherdrive/internal/middleware"
	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/httpx"
	"aetherdrive/internal/pkg/response"
)

// PublicHandler serves the unauthenticated share endpoints.
type PublicHandler struct{ svc *Service }

// NewPublicHandler creates the public share handler.
func NewPublicHandler(svc *Service) *PublicHandler { return &PublicHandler{svc: svc} }

// Public handles GET /api/v1/public/shares/{token}.
func (h *PublicHandler) Public(w http.ResponseWriter, req *http.Request) {
	sh, meta, err := h.svc.ResolvePublic(req.Context(), req.PathValue("token"))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	cookie := cookieFromRequest(req)
	out, err := h.svc.PublicMeta(req.Context(), sh, meta, cookie,
		middleware.ClientIP(req), req.UserAgent())
	if err != nil {
		apierr.Write(w, err)
		return
	}
	// Locked or unlocked: the envelope above already hides content while
	// locked (PublicMeta emits only the branding + label fields).
	response.OK(w, out)
}

// Unlock handles POST /api/v1/public/shares/{token}/unlock.
func (h *PublicHandler) Unlock(w http.ResponseWriter, req *http.Request) {
	sh, _, err := h.svc.ResolvePublic(req.Context(), req.PathValue("token"))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	var in struct {
		Password string `json:"password"`
	}
	if !httpx.DecodeJSON(w, req, &in) {
		return
	}
	cookieVal, err := h.svc.Unlock(req.Context(), sh, in.Password)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     UnlockCookieName(*sh.Token),
		Value:    cookieVal,
		Path:     "/",
		HttpOnly: true,
		Secure:   false, // LAN self-hosted default; TLS terminates upstream
		SameSite: http.SameSiteLaxMode,
		MaxAge:   UnlockTTLSecs,
	})
	response.OK(w, map[string]interface{}{"unlocked": true})
}

// Download handles GET /api/v1/public/shares/{token}/download.
func (h *PublicHandler) Download(w http.ResponseWriter, req *http.Request) {
	inline := req.URL.Query().Get("inline") == "1" || req.URL.Query().Get("inline") == "true"
	err := h.svc.servePublicDownload(req.Context(), w, req,
		req.PathValue("token"), req.URL.Query().Get("file_id"), inline)
	if err != nil {
		apierr.Write(w, err)
	}
}
