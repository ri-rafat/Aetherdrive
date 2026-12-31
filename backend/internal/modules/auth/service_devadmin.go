// DEV-phase helper (00_AI_RULES.md §10): when DEV_MODE=true the server
// guarantees the permanent dev admin account exists on every boot —
// created if missing, or synced (password / role / active / approved /
// quota) if already present — plus its storage directory. Tests for the
// first-run /setup flow run with DEV_MODE=false and never see this.
package auth

import (
	"context"
	"log"
	"time"

	"aetherdrive/internal/pkg/idgen"
	"aetherdrive/internal/pkg/storage"
)

// Canonical dev admin credentials (00_AI_RULES.md §10 — permanent until
// production hardening in Phase 5).
const (
	DevAdminUsername = "admin"
	DevAdminEmail    = "admin@aetherdrive.local"
	DevAdminPassword = "admin123"
)

// EnsureDevAdmin creates or syncs the permanent dev admin account. It is
// only ever called at startup when cfg.DevMode is true; failures are
// logged by the caller and never crash the server.
func (s *Service) EnsureDevAdmin(ctx context.Context) error {
	existing, err := s.repo.GetUserByIdent(ctx, DevAdminUsername)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)

	if existing != nil {
		// Sync an existing 'admin' row back to the canonical dev state.
		// The password is only re-hashed when it no longer verifies, so a
		// boot with an unchanged account stays cheap and quiet.
		hash := existing.PasswordHash
		if !VerifyPassword(hash, DevAdminPassword) {
			hash, err = HashPassword(DevAdminPassword)
			if err != nil {
				return err
			}
		}
		_ = s.repo.AssignGroupByName(ctx, existing.ID, "Users")
		if err := s.repo.ForceDevAdminState(ctx, existing.ID, hash, now); err != nil {
			return err
		}
		if err := storage.EnsureUserDir(s.dataDir, existing.ID); err != nil {
			return err
		}
		return nil
	}

	// Never steal a row that only collides on email — log and skip instead.
	userTaken, emailTaken, err := s.repo.ExistsIdent(ctx, DevAdminUsername, DevAdminEmail)
	if err != nil {
		return err
	}
	if userTaken || emailTaken {
		log.Printf("auth: DEV_MODE admin '%s' skipped — identity already in use", DevAdminUsername)
		return nil
	}

	hash, err := HashPassword(DevAdminPassword)
	if err != nil {
		return err
	}
	userID, err := idgen.NewULID()
	if err != nil {
		return err
	}
	if err := storage.EnsureUserDir(s.dataDir, userID); err != nil {
		return err
	}
	if err := s.repo.InsertUser(ctx, NewUserParams{
		ID: userID, Username: DevAdminUsername, Email: DevAdminEmail,
		DisplayName: "Dev Admin", PasswordHash: hash, Role: "admin",
		QuotaBytes: -1, // unlimited, per 00_AI_RULES.md §10
		IsActive:   true, IsApproved: true, Now: now,
	}); err != nil {
		return err
	}
	_ = s.repo.AssignGroupByName(ctx, userID, "Users")
	s.settings.LogActivity(ctx, userID, "auth.dev_admin_boot", "", "")
	return nil
}
