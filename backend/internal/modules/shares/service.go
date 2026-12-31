// Shares service core: construction, share creation with live admin
// policy enforcement, listing, owner updates, and revocation. Modules
// interact through service symbols (00_AI_RULES.md §1): the files service
// finalizes File Drop uploads; the auth module supplies the same Argon2id
// password tuner used for account passwords.
package shares

import (
	"context"
	"database/sql"
	"strconv"
	"strings"
	"time"

	"aetherdrive/internal/modules/auth"
	"aetherdrive/internal/modules/files"
	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/cryptostream"
	"aetherdrive/internal/pkg/idgen"
	"aetherdrive/internal/pkg/notifier"
	"aetherdrive/internal/pkg/store"
)

// Service is the shares module's business-logic core.
type Service struct {
	repo     *Repo
	settings *store.Store
	files    *files.Service
	keys     *cryptostream.KeyManager
	dataDir  string
	live     *LiveTracker
	notify   notifier.Notifier // Phase 6A dual-role notification center
}

// NewService builds the shares service.
func NewService(read, write *sql.DB, settings *store.Store, dataDir string,
	keys *cryptostream.KeyManager, filesSvc *files.Service) *Service {
	return &Service{
		repo: NewRepo(read, write), settings: settings, files: filesSvc,
		dataDir: dataDir, keys: keys, live: NewLiveTracker(),
	}
}

// Live exposes the in-memory active-download tracker for handlers.
func (s *Service) Live() *LiveTracker { return s.live }

// SetNotifier injects the Phase 6A notification service (optional).
func (s *Service) SetNotifier(n notifier.Notifier) { s.notify = n }

func newULID() (string, error) { return idgen.NewULID() }

// newShareToken returns a cryptographically random 24-char URL-safe token.
func newShareToken() (string, error) {
	return idgen.NewBase64URLToken(18) // 18 bytes → 24 URL-safe chars
}

// CreateInput is the POST /shares request body.
type CreateInput struct {
	FileID       string  `json:"file_id"`
	ShareType    string  `json:"share_type"` // public | user | group
	Permission   string  `json:"permission"`
	Label        string  `json:"label"`
	Note         string  `json:"note"`
	Password     string  `json:"password"`
	TargetUserID string  `json:"target_user_id"`
	TargetGroup  string  `json:"target_group_id"`
	ExpiresAt    *string `json:"expires_at"`
	MaxDownloads *int    `json:"max_downloads"`
	// Phase 9C: optional per-share after-download note (nil = inherit).
	AfterDownloadEnabled *bool   `json:"after_download_enabled"`
	AfterDownloadNote    *string `json:"after_download_note"`
}

// Create validates the file + live admin sharing policies, then inserts
// the share row. Public links get a random token; internal grants target a
// user or group id.
func (s *Service) Create(ctx context.Context, user *authctx.User, in CreateInput) (*Share, error) {
	meta, err := s.repo.GetFileMeta(ctx, strings.TrimSpace(in.FileID))
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if meta == nil || meta.UserID != user.ID || meta.TrashedAt != nil {
		return nil, apierr.NotFound("not_found", "file or folder not found")
	}
	perm := strings.ToLower(strings.TrimSpace(in.Permission))
	if perm == "" {
		perm = "view"
	}
	switch perm {
	case "view", "download", "edit", "upload_only":
	default:
		return nil, apierr.BadRequest("bad_request", "permission must be view, download, edit, or upload_only")
	}
	if perm == "upload_only" && !meta.IsFolder {
		return nil, apierr.BadRequest("bad_request", "upload-only file drops require a folder")
	}
	shareType := strings.ToLower(strings.TrimSpace(in.ShareType))
	switch shareType {
	case "public", "user", "group":
	default:
		return nil, apierr.BadRequest("bad_request", "share_type must be public, user, or group")
	}
	if shareType == "public" {
		if err := s.enforcePublicPolicy(ctx, perm, &in); err != nil {
			return nil, err
		}
	} else {
		if err := s.enforceInternalPolicy(ctx, user, &in, perm, meta.IsFolder); err != nil {
			return nil, err
		}
	}
	if strings.TrimSpace(in.Password) != "" {
		if err := s.enforcePasswordPolicy(in.Password); err != nil {
			return nil, err
		}
	}

	sh := &Share{
		ShareType: shareType, Permission: perm,
		Label: strings.TrimSpace(in.Label), Note: strings.TrimSpace(in.Note),
		IsActive: true, CreatedAt: NowRFC3339(),
	}
	if in.MaxDownloads != nil && *in.MaxDownloads > 0 {
		sh.MaxDownloads = *in.MaxDownloads
	}
	if in.ExpiresAt != nil && strings.TrimSpace(*in.ExpiresAt) != "" {
		v := strings.TrimSpace(*in.ExpiresAt)
		sh.ExpiresAt = &v
	}
	if shareType == "public" {
		token, terr := newShareToken()
		if terr != nil {
			return nil, apierr.Internal(terr)
		}
		sh.Token = &token
		if err := s.applyAfterDownloadDefaults(ctx, user.ID, in, sh); err != nil {
			return nil, err
		}
	} else if shareType == "user" {
		sh.TargetUserID = &in.TargetUserID
	} else {
		sh.TargetGroup = &in.TargetGroup
	}
	if strings.TrimSpace(in.Password) != "" {
		hash, herr := auth.HashPassword(in.Password)
		if herr != nil {
			return nil, apierr.Internal(herr)
		}
		sh.PasswordHash = hash
	}
	id, err := newULID()
	if err != nil {
		return nil, apierr.Internal(err)
	}
	sh.ID = id
	sh.FileID = meta.ID
	sh.OwnerID = user.ID
	if err := s.repo.Insert(ctx, sh); err != nil {
		return nil, apierr.Internal(err)
	}
	s.notifyShareCreated(ctx, user, sh, meta)
	return s.repo.GetByID(ctx, sh.ID)
}

// notifyShareCreated fires the Phase 6A "shared with you" notification to
// internal-share recipients (one user, or every active member of a group).
func (s *Service) notifyShareCreated(ctx context.Context, owner *authctx.User, sh *Share, meta *FileMeta) {
	if s.notify == nil {
		return
	}
	ownerName := owner.DisplayName
	if ownerName == "" {
		ownerName = owner.Username
	}
	body := ownerName + " shared \"" + meta.Name + "\" with you"
	entry := func(userID string) {
		s.notify.NotifyUser(ctx, notifier.Entry{
			UserID: userID, Audience: "user", Category: "share", Severity: "info",
			Title: "Shared with you", Body: body, ActionURL: "/files?view=shared",
		})
	}
	if sh.ShareType == "user" && sh.TargetUserID != nil {
		entry(*sh.TargetUserID)
		return
	}
	if sh.ShareType == "group" && sh.TargetGroup != nil {
		for _, id := range s.repo.GroupMemberIDs(ctx, *sh.TargetGroup) {
			if id != owner.ID {
				entry(id)
			}
		}
	}
}

// enforcePublicPolicy rejects public shares blocked by admin policy and
// applies the admin default expiry/download-limit when the owner left the
// fields empty.
func (s *Service) enforcePublicPolicy(ctx context.Context, perm string, in *CreateInput) error {
	allow, err := s.settings.BoolSetting(ctx, store.KeySharingAllowPublicLinks)
	if err == nil && !allow {
		return apierr.Forbidden("sharing_disabled", "public share links are disabled by the administrator")
	}
	if perm == "upload_only" {
		up, uerr := s.settings.BoolSetting(ctx, store.KeySharingAllowPublicUpload)
		if uerr == nil && !up {
			return apierr.Forbidden("file_drop_disabled", "public file-drop uploads are disabled by the administrator")
		}
	}
	reqPw, perr := s.settings.BoolSetting(ctx, store.KeySharingRequirePassword)
	if perr == nil && reqPw && strings.TrimSpace(in.Password) == "" {
		return apierr.Forbidden("password_required", "the administrator requires a password on every share link")
	}
	if in.ExpiresAt == nil || strings.TrimSpace(*in.ExpiresAt) == "" {
		if days, derr := s.settingInt(ctx, store.KeySharingDefaultExpiryDays); derr == nil && days > 0 {
			st := time.Now().UTC().Add(time.Duration(days) * 24 * time.Hour).Format(time.RFC3339)
			in.ExpiresAt = &st
		}
	}
	if in.MaxDownloads == nil || *in.MaxDownloads <= 0 {
		if def, derr := s.settingInt(ctx, store.KeySharingDefaultMaxDls); derr == nil && def > 0 {
			in.MaxDownloads = &def
		}
	}
	return nil
}

// enforceInternalPolicy validates a user/group grant against policy.
func (s *Service) enforceInternalPolicy(ctx context.Context, user *authctx.User, in *CreateInput, perm string, isFolder bool) error {
	allow, err := s.settings.BoolSetting(ctx, store.KeySharingAllowInternal)
	if err == nil && !allow {
		return apierr.Forbidden("internal_sharing_disabled", "sharing with people and groups is disabled by the administrator")
	}
	in.TargetUserID = strings.TrimSpace(in.TargetUserID)
	in.TargetGroup = strings.TrimSpace(in.TargetGroup)
	if in.ShareType == "user" {
		ok, uerr := s.repo.UserExists(ctx, in.TargetUserID)
		if uerr != nil {
			return apierr.Internal(uerr)
		}
		if !ok || in.TargetUserID == user.ID {
			return apierr.BadRequest("bad_request", "select an active user to share with")
		}
	} else {
		ok, gerr := s.repo.GroupExists(ctx, in.TargetGroup)
		if gerr != nil {
			return apierr.Internal(gerr)
		}
		if !ok {
			return apierr.BadRequest("bad_request", "select an existing group to share with")
		}
	}
	if perm == "upload_only" && !isFolder {
		return apierr.BadRequest("bad_request", "upload-only file drops require a folder")
	}
	return nil
}

// enforcePasswordPolicy rejects too-short share passwords.
func (s *Service) enforcePasswordPolicy(pw string) error {
	if len(pw) < 4 {
		return apierr.BadRequest("bad_request", "share password must be at least 4 characters")
	}
	return nil
}

// settingInt reads an integer setting with fallback 0.
func (s *Service) settingInt(ctx context.Context, key string) (int, error) {
	v, err := s.settings.Setting(ctx, key)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(v))
}

// List returns the owner's shares (scope by_link|by_me) or shares granted
// to the caller (scope with_me), enriched with live active-download counts.
func (s *Service) List(ctx context.Context, user *authctx.User, scope, fileID string) ([]Share, error) {
	var list []Share
	var err error
	if scope == "with_me" {
		list, err = s.repo.ListForRecipient(ctx, user.ID)
	} else {
		list, err = s.repo.ListByOwner(ctx, user.ID, scope, strings.TrimSpace(fileID))
	}
	if err != nil {
		return nil, apierr.Internal(err)
	}
	for i := range list {
		list[i].ActiveDownloads = s.live.ActiveDownloads(list[i].ID)
		list[i].Remaining = list[i].DownloadsRemaining()
	}
	return list, nil
}
