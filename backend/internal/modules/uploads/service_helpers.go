// service_helpers.go \u2014 quota-warning notification + int formatting helpers
// (split from service.go for the 300-line budget).
package uploads

import (
	"context"
	"strings"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/notifier"
	"aetherdrive/internal/pkg/quota"
)

// maybeQuotaWarning sends the deduplicated 85%+ storage quota warning.
func (s *Service) maybeQuotaWarning(ctx context.Context, userID string) {
	if s.notify == nil {
		return
	}
	used, limit, err := quota.UsedAndQuota(ctx, s.readDB, userID)
	if err != nil || limit <= 0 || used*100 < limit*85 {
		return
	}
	pct := used * 100 / limit
	s.notify.NotifyDeduplicated(ctx, notifier.Entry{
		UserID:    userID,
		Audience:  "user",
		Category:  "quota",
		Severity:  "warning",
		Title:     "Storage quota almost full",
		Body:      "You have used " + itoa(int(pct)) + "% of your storage quota.",
		ActionURL: "/files?view=all",
		DedupKey:  "quota85:" + userID,
	})
}

// Abort cancels an upload and removes its .part file.
func (s *Service) Abort(ctx context.Context, user *authctx.User, id string) error {
	sess, err := s.getOwned(ctx, user.ID, id)
	if err != nil {
		return err
	}
	if err := s.repo.Delete(ctx, user.ID, id); err != nil {
		return apierr.Internal(err)
	}
	RemovePartFile(sess.TempPath)
	s.zWriters.Delete(id)
	return nil
}

func (s *Service) getOwned(ctx context.Context, userID, id string) (*Session, error) {
	sess, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if sess == nil {
		return nil, ErrNotFound
	}
	return sess, nil
}

func itoaList(nums []int) string {
	out := make([]string, 0, len(nums))
	for i, n := range nums {
		if i >= 32 {
			out = append(out, "…")
			break
		}
		out = append(out, itoa(n))
	}
	return strings.Join(out, ",")
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
