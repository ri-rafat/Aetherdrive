// Admin 1-time reset links (Phase 8C-2): generate a 15-minute single-use
// token so an administrator can hand the user a safe reset URL without ever
// knowing (or choosing) the user's new password. Only the SHA-256 of the
// token is stored in password_resets (kind = 'admin_link').
package admin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/idgen"
)

// resetLinkTTL is the validity window of an admin-generated reset token.
const resetLinkTTL = 15 * time.Minute

// CreateResetLink creates one single-use reset token for userID and returns
// the SPA reset path plus its expiry. The plaintext token is never logged.
func (s *Service) CreateResetLink(ctx context.Context, actor *authctx.User, userID string) (map[string]interface{}, error) {
	target, err := s.repo.GetUser(ctx, userID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if target == nil {
		return nil, apierr.NotFound("not_found", "user not found")
	}
	token, err := idgen.NewBase64URLToken(32)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	id, err := idgen.NewULID()
	if err != nil {
		return nil, apierr.Internal(err)
	}
	sum := sha256.Sum256([]byte(token))
	now := time.Now().UTC()
	expires := now.Add(resetLinkTTL)
	if err := s.repo.InsertAdminReset(ctx, id, userID, hex.EncodeToString(sum[:]),
		expires.Format(time.RFC3339), now.Format(time.RFC3339)); err != nil {
		return nil, apierr.Internal(err)
	}
	s.settings.LogActivity(ctx, actor.ID, "admin.reset_link_create", userID, "")
	return map[string]interface{}{
		"reset_path": "/reset/" + token,
		"expires_at": expires.Format(time.RFC3339),
	}, nil
}
