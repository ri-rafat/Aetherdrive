// branding_repo.go — SQL for per-user public-share branding (Phase 9C).
// Kept alongside the service so the shares module owns its own tables; all
// statements are parameterized and run over the dual read/write pools.
package shares

import (
	"context"
	"database/sql"
	"strings"
)

// UserBranding is one owner's customizable public share-page identity.
type UserBranding struct {
	BrandName            string
	BrandBio             string
	BrandURL             string
	LogoVersion          string
	AfterDownloadEnabled bool
	AfterDownloadNote    string
}

// GetUserBranding loads one user's share branding (zero value when absent).
func (r *Repo) GetUserBranding(ctx context.Context, userID string) (*UserBranding, error) {
	var (
		b  UserBranding
		en int
	)
	err := r.Read.QueryRowContext(ctx, `
		SELECT COALESCE(share_brand_name,''), COALESCE(share_brand_bio,''),
			COALESCE(share_brand_url,''), COALESCE(share_logo_version,''),
			COALESCE(share_after_download_enabled,0),
			COALESCE(share_after_download_note,'')
		FROM users WHERE id = ?`, userID).
		Scan(&b.BrandName, &b.BrandBio, &b.BrandURL, &b.LogoVersion, &en, &b.AfterDownloadNote)
	if err == sql.ErrNoRows {
		return &UserBranding{}, nil
	}
	if err != nil {
		return nil, err
	}
	b.AfterDownloadEnabled = en == 1
	return &b, nil
}

// UpdateUserBranding applies column sets to one user row.
func (r *Repo) UpdateUserBranding(ctx context.Context, userID string, sets []string, args ...interface{}) error {
	if len(sets) == 0 {
		return nil
	}
	q := "UPDATE users SET " + strings.Join(sets, ", ") + " WHERE id = ?"
	args = append(args, userID)
	_, err := r.Write.ExecContext(ctx, q, args...)
	return err
}
