// Package authctx defines the authenticated-user entity shared by the
// middleware, auth, and admin modules, plus request-context helpers.
// Keeping the type in internal/pkg avoids any module-to-module imports
// for shared symbols (00_AI_RULES.md §1).
package authctx

import "context"

// User is the canonical user entity. All timestamps are RFC3339 UTC strings.
type User struct {
	ID            string   `json:"id"`
	Username      string   `json:"username"`
	Email         string   `json:"email"`
	DisplayName   string   `json:"display_name"`
	Role          string   `json:"role"`
	QuotaBytes    int64    `json:"quota_bytes"`
	UsedBytes     int64    `json:"used_bytes"`
	IsActive      bool     `json:"is_active"`
	IsApproved    bool     `json:"is_approved"`
	CreatedAt     string   `json:"created_at"`
	UpdatedAt     string   `json:"updated_at"`
	LastLoginAt   *string  `json:"last_login_at"`
	Phone         string   `json:"phone"`
	Bio           string   `json:"bio"`
	Timezone      string   `json:"timezone"`
	HasAvatar     bool     `json:"has_avatar"`
	AvatarURL     string   `json:"avatar_url"`
	Groups        []string `json:"groups"`
	AvatarVersion string   `json:"-"`
	SessionID     string   `json:"-"` // session that authenticated this request; never serialized
}

// ApplyAvatar derives has_avatar/avatar_url from AvatarVersion.
func (u *User) ApplyAvatar() {
	if u.AvatarVersion != "" {
		u.HasAvatar = true
		u.AvatarURL = "/api/v1/users/" + u.ID + "/avatar?v=" + u.AvatarVersion
	} else {
		u.HasAvatar = false
		u.AvatarURL = ""
	}
	if u.Groups == nil {
		u.Groups = []string{}
	}
	if u.Timezone == "" {
		u.Timezone = "UTC"
	}
}

// IsAdmin reports whether the user holds the admin role.
func (u *User) IsAdmin() bool { return u.Role == "admin" }

// QuotaPercent returns used/quota as a percentage (0–100+), or nil when the
// quota is unlimited (quota_bytes < 0).
func (u *User) QuotaPercent() *float64 {
	if u.QuotaBytes < 0 {
		return nil
	}
	if u.QuotaBytes == 0 {
		zero := 0.0
		if u.UsedBytes > 0 {
			zero = 100
		}
		return &zero
	}
	p := float64(u.UsedBytes) / float64(u.QuotaBytes) * 100
	return &p
}

type ctxKey struct{}

// WithUser returns a context carrying the authenticated user.
func WithUser(ctx context.Context, u *User) context.Context {
	return context.WithValue(ctx, ctxKey{}, u)
}

// FromContext retrieves the authenticated user, if any.
func FromContext(ctx context.Context) (*User, bool) {
	u, ok := ctx.Value(ctxKey{}).(*User)
	return u, ok && u != nil
}
