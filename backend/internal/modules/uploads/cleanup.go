// Uploads reaper: purges expired abandoned upload sessions (>24h) and
// their temp chunk directories so data/tmp never bloats. This is the one
// documented exception to the bounded-goroutine rule (00_AI_RULES.md §4):
// a single fixed lifecycle goroutine started at boot and stopped with the
// server context — never per-request, never growable.
package uploads

import (
	"context"
	"log"
	"time"
)

// CleanupInterval is how often the reaper runs.
const CleanupInterval = time.Hour

// StartCleanup launches the reaper goroutine. It purges once immediately
// (boot hygiene) and then every CleanupInterval until ctx is cancelled.
func StartCleanup(ctx context.Context, svc *Service) {
	go func() {
		purge := func() {
			cutoff := time.Now().UTC().Add(-SessionTTL).Format(time.RFC3339)
			expired, err := svc.repo.ListExpired(ctx, cutoff)
			if err != nil {
				log.Printf("uploads: reaper query failed: %v", err)
				return
			}
			for _, sess := range expired {
				dctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				if derr := svc.repo.Delete(dctx, sess.UserID, sess.ID); derr != nil {
					log.Printf("uploads: reaper delete %s failed: %v", sess.ID, derr)
				}
				RemovePartFile(sess.TempPath)
				cancel()
			}
			if len(expired) > 0 {
				log.Printf("uploads: reaper purged %d expired upload session(s)", len(expired))
			}
		}
		purge()
		ticker := time.NewTicker(CleanupInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				purge()
			}
		}
	}()
}
