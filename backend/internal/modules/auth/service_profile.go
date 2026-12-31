// Auth service, part 3: personal profile updates + avatar + privacy.
package auth

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
)

const maxDisplayLen = 128

func (s *Service) enrich(ctx context.Context, u *authctx.User) *authctx.User {
	if u == nil {
		return u
	}
	u.ApplyAvatar()
	names, err := s.repo.UserGroupNames(ctx, u.ID)
	if err == nil && names != nil {
		u.Groups = names
	} else if u.Groups == nil {
		u.Groups = []string{}
	}
	return u
}

func (s *Service) enrichDB(ctx context.Context, u *dbUser) userView {
	c := u.User
	s.enrich(ctx, &c)
	return c
}

type userView = authctx.User

// UpdateProfileInput is PATCH /auth/profile body (all optional except validation).
type UpdateProfileInput struct {
	DisplayName     *string `json:"display_name"`
	Phone           *string `json:"phone"`
	Bio             *string `json:"bio"`
	Timezone        *string `json:"timezone"`
	Username        *string `json:"username"`
	Email           *string `json:"email"`
	CurrentPassword string  `json:"current_password"`
}

func cleanField(v *string, max int, name string) (*string, error) {
	if v == nil {
		return nil, nil
	}
	s := strings.TrimSpace(*v)
	if len(s) > max {
		return nil, apierr.BadRequest("bad_request", name+" must be at most "+strconv.Itoa(max)+" characters")
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return nil, apierr.BadRequest("bad_request", name+" contains control characters")
		}
	}
	return &s, nil
}

func (s *Service) UpdateProfile(ctx context.Context, user *authctx.User, in UpdateProfileInput, ip string) (*authctx.User, error) {
	fresh, err := s.repo.GetUserByID(ctx, user.ID)
	if err != nil || fresh == nil {
		return nil, apierr.Internal(err)
	}
	upd := ProfileUpdate{Now: time.Now().UTC().Format(time.RFC3339)}
	if in.DisplayName != nil {
		v, err := cleanField(in.DisplayName, maxDisplayLen, "display_name")
		if err != nil {
			return nil, err
		}
		if *v == "" {
			return nil, apierr.BadRequest("bad_request", "display_name must be 1-128 characters")
		}
		upd.DisplayName = v
	}
	if upd.Phone, err = cleanField(in.Phone, 64, "phone"); err != nil {
		return nil, err
	}
	if upd.Bio, err = cleanField(in.Bio, 500, "bio"); err != nil {
		return nil, err
	}
	if upd.Timezone, err = cleanField(in.Timezone, 64, "timezone"); err != nil {
		return nil, err
	}
	if upd.Timezone != nil && *upd.Timezone == "" {
		t := "UTC"
		upd.Timezone = &t
	}

	identityChange := false
	var newUsername, newEmail string
	policy, err := s.CurrentPolicy(ctx)
	if err != nil {
		return nil, err
	}
	if in.Username != nil {
		nu, err := NormalizeUsername(*in.Username)
		if err != nil {
			return nil, err
		}
		if nu != fresh.Username {
			if err := ValidateUsernamePolicy(policy, nu, false); err != nil {
				return nil, err
			}
			newUsername = nu
			identityChange = true
			upd.Username = &nu
		}
	}
	if in.Email != nil {
		ne, err := NormalizeEmail(*in.Email)
		if err != nil {
			return nil, err
		}
		if err := ValidateEmailDomain(policy, ne); err != nil {
			return nil, err
		}
		if ne != fresh.Email {
			newEmail = ne
			identityChange = true
			upd.Email = &ne
		}
	}
	if identityChange {
		if in.CurrentPassword == "" || !VerifyPassword(fresh.PasswordHash, in.CurrentPassword) {
			return nil, apierr.Unauthorized("INVALID_PASSWORD", "current password is required and must be correct to change username or email")
		}
		// uniqueness check specific codes
		checkU, checkE := fresh.Username, fresh.Email
		if newUsername != "" {
			checkU = newUsername
		}
		if newEmail != "" {
			checkE = newEmail
		}
		ut, et, err := s.repo.ExistsIdentForOther(ctx, user.ID, checkU, checkE)
		if err != nil {
			return nil, apierr.Internal(err)
		}
		if newUsername != "" && ut {
			return nil, apierr.Conflict("USERNAME_TAKEN", "username is already taken")
		}
		if newEmail != "" && et {
			return nil, apierr.Conflict("EMAIL_TAKEN", "email is already registered")
		}
	}
	if err := s.repo.UpdateProfileFields(ctx, user.ID, upd); err != nil {
		if col, ok := IsConflict(err); ok && col != "" {
			return nil, apierr.Conflict(strings.ToUpper(col)+"_TAKEN", col+" already in use")
		}
		return nil, apierr.Internal(err)
	}
	if identityChange {
		s.settings.LogActivity(ctx, user.ID, "auth.profile_identity_change", newUsername+":"+newEmail, ip)
	} else {
		s.settings.LogActivity(ctx, user.ID, "auth.profile_update", "", ip)
	}
	updated, err := s.repo.GetUserByID(ctx, user.ID)
	if err != nil || updated == nil {
		return nil, apierr.Internal(err)
	}
	c := updated.User
	s.enrich(ctx, &c)
	return &c, nil
}

// --- avatars ---

const MaxAvatarBytes = 2 << 20

var avatarFormats = []struct {
	ext         string
	contentType string
}{
	{".png", "image/png"}, {".jpg", "image/jpeg"}, {".webp", "image/webp"},
}

func detectAvatar(data []byte) (string, string, bool) {
	if len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
		return ".png", "image/png", true
	}
	if len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
		return ".webp", "image/webp", true
	}
	if len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
		return ".jpg", "image/jpeg", true
	}
	return "", "", false
}

func (s *Service) avatarDir() string { return filepath.Join(s.dataDir, "avatars") }

func (s *Service) FindAvatar(userID string) (string, string) {
	for _, f := range avatarFormats {
		p := filepath.Join(s.avatarDir(), userID+f.ext)
		if st, err := os.Stat(p); err == nil && !st.IsDir() && st.Size() > 0 {
			return p, f.contentType
		}
	}
	return "", ""
}

func (s *Service) UploadAvatar(ctx context.Context, user *authctx.User, data []byte, ip string) (map[string]interface{}, error) {
	if len(data) == 0 {
		return nil, apierr.BadRequest("bad_request", "avatar file is empty")
	}
	if len(data) > MaxAvatarBytes {
		return nil, apierr.New(413, "too_large", "avatar must be 2 MB or smaller")
	}
	ext, _, ok := detectAvatar(data)
	if !ok {
		return nil, apierr.BadRequest("bad_request", "avatar must be a valid PNG, JPG, or WebP image")
	}
	dir := s.avatarDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, apierr.Internal(err)
	}
	stamp := strconv.FormatInt(time.Now().UTC().UnixNano(), 10)
	tmp := filepath.Join(dir, ".upload-"+user.ID+"-"+stamp+ext)
	if err := os.WriteFile(tmp, data, 0o640); err != nil {
		return nil, apierr.Internal(err)
	}
	for _, f := range avatarFormats {
		if f.ext != ext {
			_ = os.Remove(filepath.Join(dir, user.ID+f.ext))
		}
	}
	if err := os.Rename(tmp, filepath.Join(dir, user.ID+ext)); err != nil {
		_ = os.Remove(tmp)
		return nil, apierr.Internal(err)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if err := s.repo.SetAvatarVersion(ctx, user.ID, stamp, now); err != nil {
		return nil, apierr.Internal(err)
	}
	s.settings.LogActivity(ctx, user.ID, "auth.avatar_update", ext, ip)
	return map[string]interface{}{"has_avatar": true, "avatar_url": "/api/v1/users/" + user.ID + "/avatar?v=" + stamp}, nil
}

func (s *Service) DeleteAvatar(ctx context.Context, user *authctx.User, ip string) error {
	dir := s.avatarDir()
	for _, f := range avatarFormats {
		_ = os.Remove(filepath.Join(dir, user.ID+f.ext))
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if err := s.repo.SetAvatarVersion(ctx, user.ID, "", now); err != nil {
		return apierr.Internal(err)
	}
	s.settings.LogActivity(ctx, user.ID, "auth.avatar_delete", "", ip)
	return nil
}
