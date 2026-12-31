// Admin service, Phase 4C encryption at rest: live status payload and the
// single-worker legacy plaintext migration trigger. All work delegates to
// the files service symbols; SQL and crypto live in their own modules.
package admin

import (
	"context"
	"fmt"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/store"
)

const encryptionAlgorithmLabel = "AES-256-GCM (64 KB chunked)"

// EncryptionStatusPayload is the GET /admin/encryption/status response body.
type EncryptionStatusPayload struct {
	Enabled              bool   `json:"enabled"`
	Algorithm            string `json:"algorithm"`
	KeySource            string `json:"key_source"`
	KeyFileModeOK        bool   `json:"key_file_mode_ok"`
	EncryptedFilesCount  int64  `json:"encrypted_files_count"`
	LegacyPlaintextCount int64  `json:"legacy_plaintext_count"`
	EncryptedBytes       int64  `json:"encrypted_bytes"`
	PlaintextBytes       int64  `json:"plaintext_bytes"`
	Migrating            bool   `json:"migrating"`
}

// MigrationTriggerResult is the POST /admin/encryption/migrate-legacy body.
type MigrationTriggerResult struct {
	Queued    int  `json:"queued"`
	Migrating bool `json:"migrating"`
}

// EncryptionStatus reports live encryption-at-rest posture and coverage.
func (s *Service) EncryptionStatus(ctx context.Context) (*EncryptionStatusPayload, error) {
	enabled, err := s.settings.BoolSetting(ctx, store.KeyEncryptionAtRest)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	out := &EncryptionStatusPayload{
		Enabled:   enabled,
		Algorithm: encryptionAlgorithmLabel,
		KeySource: "file",
	}
	if s.keys != nil {
		out.KeySource = s.keys.KeySource()
		out.KeyFileModeOK = s.keys.KeyFileModeOK()
	}
	if s.filesSvc != nil {
		st, serr := s.filesSvc.EncryptionStats(ctx)
		if serr != nil {
			return nil, serr
		}
		out.EncryptedFilesCount = st.EncryptedFilesCount
		out.LegacyPlaintextCount = st.LegacyPlaintextCount
		out.EncryptedBytes = st.EncryptedBytes
		out.PlaintextBytes = st.PlaintextBytes
		out.Migrating = s.filesSvc.Migrating()
	}
	return out, nil
}

// TriggerLegacyMigration enqueues the background migration of legacy
// plaintext blobs. Idempotent: returns queued=0 while one is active.
func (s *Service) TriggerLegacyMigration(ctx context.Context, actor *authctx.User) (*MigrationTriggerResult, error) {
	if s.filesSvc == nil {
		return nil, apierr.Internal(fmt.Errorf("files service not wired"))
	}
	queued, err := s.filesSvc.StartLegacyMigration()
	if err != nil {
		return nil, apierr.Internal(err)
	}
	s.settings.LogActivity(ctx, actor.ID, "admin.encryption_migrate_legacy",
		"queued="+itoa(queued), "")
	return &MigrationTriggerResult{Queued: queued, Migrating: s.filesSvc.Migrating()}, nil
}
