// Phase 11C: revocable WebDAV app passwords — list, create (max 15 per
// user, password confirmed, shown ONCE), owner-scoped revoke.
package auth

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"net/http"
	"strings"
	"time"

	"aetherdrive/internal/middleware"
	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/idgen"
	"aetherdrive/internal/pkg/response"
)

const (
	maxAppPasswords  = 15
	appPasswordLead  = "ad_app_"
	appPasswordChars = 24
	appPasswordPeek  = len(appPasswordLead) + 6 // stored token_prefix
)

// CreateAppPasswordInput is the POST /auth/app-passwords body.
type CreateAppPasswordInput struct {
	Label           string `json:"label"`
	CurrentPassword string `json:"current_password"`
}

// CreateAppPasswordResult carries the one-time plaintext password.
type CreateAppPasswordResult struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Password  string `json:"password"`
	CreatedAt string `json:"created_at"`
}

func generateAppPassword() (string, error) {
	raw := make([]byte, 15) // 15 bytes → 24 Base32 chars (no padding)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	enc := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(raw)
	return appPasswordLead + enc, nil
}

// ListAppPasswords returns the caller's safe app-password views.
func (s *Service) ListAppPasswords(ctx context.Context, user *authctx.User) ([]AppPasswordView, error) {
	rows, err := s.repo.ListAppPasswords(ctx, user.ID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	out := make([]AppPasswordView, 0, len(rows))
	for _, r := range rows {
		out = append(out, AppPasswordView{
			ID: r.ID, Label: r.Label, TokenPrefix: r.TokenPrefix,
			LastUsedAt: r.LastUsedAt, CreatedAt: r.CreatedAt,
		})
	}
	return out, nil
}

// CreateAppPassword confirms the account password, generates an
// ad_app_<24 base32> password, and stores only its Argon2id hash.
func (s *Service) CreateAppPassword(ctx context.Context, user *authctx.User, in CreateAppPasswordInput, ip string) (*CreateAppPasswordResult, error) {
	label := strings.TrimSpace(in.Label)
	if label == "" || len(label) > 64 {
		return nil, apierr.BadRequest("bad_request", "label must be 1-64 characters")
	}
	fresh, err := s.repo.GetUserByID(ctx, user.ID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if fresh == nil || !VerifyPassword(fresh.PasswordHash, in.CurrentPassword) {
		return nil, apierr.Unauthorized("INVALID_CREDENTIALS", "current password is incorrect")
	}
	count, err := s.repo.CountAppPasswords(ctx, user.ID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if count >= maxAppPasswords {
		return nil, apierr.Conflict("limit_reached", "maximum of 15 app passwords reached")
	}
	password, err := generateAppPassword()
	if err != nil {
		return nil, apierr.Internal(err)
	}
	hash, err := HashPassword(password)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	id, err := idgen.NewULID()
	if err != nil {
		return nil, apierr.Internal(err)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	row := AppPasswordRow{
		ID: id, UserID: user.ID, Label: label, TokenPrefix: password[:appPasswordPeek],
		TokenHash: hash, CreatedAt: now,
	}
	if err := s.repo.InsertAppPassword(ctx, row); err != nil {
		return nil, apierr.Internal(err)
	}
	s.settings.LogActivity(ctx, user.ID, "auth.app_password_create", label, ip)
	return &CreateAppPasswordResult{ID: id, Label: label, Password: password, CreatedAt: now}, nil
}

// DeleteAppPassword revokes one of the caller's app passwords immediately.
// Bumping users.updated_at invalidates the WebDAV credential cache at once.
func (s *Service) DeleteAppPassword(ctx context.Context, user *authctx.User, id, ip string) error {
	n, err := s.repo.DeleteAppPassword(ctx, user.ID, id)
	if err != nil {
		return apierr.Internal(err)
	}
	if n == 0 {
		return apierr.NotFound("not_found", "app password not found")
	}
	_ = s.repo.TouchUpdatedAt(ctx, user.ID, time.Now().UTC().Format(time.RFC3339))
	if s.revokeCreds != nil {
		s.revokeCreds(user.ID)
	}
	s.settings.LogActivity(ctx, user.ID, "auth.app_password_revoke", id, ip)
	return nil
}

// ListAppPasswordsHandler handles GET /api/v1/auth/app-passwords.
func (h *Handler) ListAppPasswordsHandler(w http.ResponseWriter, req *http.Request) {
	list, err := h.svc.ListAppPasswords(req.Context(), mustUser(req))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"app_passwords": list})
}

// CreateAppPasswordHandler handles POST /api/v1/auth/app-passwords.
func (h *Handler) CreateAppPasswordHandler(w http.ResponseWriter, req *http.Request) {
	var in CreateAppPasswordInput
	if !decodeJSON(w, req, &in) {
		return
	}
	result, err := h.svc.CreateAppPassword(req.Context(), mustUser(req), in, middleware.ClientIP(req))
	if err != nil {
		apierr.Write(w, err)
		return
	}
	response.Created(w, result)
}

// DeleteAppPasswordHandler handles DELETE /api/v1/auth/app-passwords/{id}.
func (h *Handler) DeleteAppPasswordHandler(w http.ResponseWriter, req *http.Request) {
	if err := h.svc.DeleteAppPassword(req.Context(), mustUser(req), req.PathValue("id"), middleware.ClientIP(req)); err != nil {
		apierr.Write(w, err)
		return
	}
	response.OK(w, map[string]bool{"revoked": true})
}
