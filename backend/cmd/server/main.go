// AetherDrive server entrypoint — single binary, embedded SPA, SQLite WAL.
// Standard net/http routing only (00_AI_RULES.md §2). Route wiring lives in
// routes.go; this file owns lifecycle: config → DB → migrations → services
// → HTTP server → graceful shutdown.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"aetherdrive/internal/config"
	"aetherdrive/internal/db"
	"aetherdrive/internal/middleware"
	"aetherdrive/internal/modules/admin"
	"aetherdrive/internal/modules/auth"
	"aetherdrive/internal/modules/files"
	"aetherdrive/internal/modules/folders"
	"aetherdrive/internal/modules/notifications"
	"aetherdrive/internal/modules/shares"
	"aetherdrive/internal/modules/tags"
	"aetherdrive/internal/modules/uploads"
	"aetherdrive/internal/modules/versions"
	"aetherdrive/internal/modules/webdav"
	"aetherdrive/internal/pkg/cryptostream"
	"aetherdrive/internal/pkg/store"
	"aetherdrive/web"
)

func main() {
	cfg := config.Load()
	middleware.SetTrustProxy(cfg.TrustProxy)

	handle, err := db.Open(cfg.DBPath())
	if err != nil {
		log.Fatalf("aetherdrive: database: %v", err)
	}
	defer handle.Close()

	// Embedded migrations run before any handler is registered.
	if err := db.Migrate(handle.Write); err != nil {
		log.Fatalf("aetherdrive: migrations: %v", err)
	}

	// Phase 2 storage layout: blob root + upload temp root (01_SYSTEM_DESIGN).
	if err := os.MkdirAll(filepath.Join(cfg.DataDir, "storage", "users"), 0o755); err != nil {
		log.Fatalf("aetherdrive: storage dir: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(cfg.DataDir, "tmp", "uploads"), 0o755); err != nil {
		log.Fatalf("aetherdrive: tmp dir: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(cfg.DataDir, "branding"), 0o755); err != nil {
		log.Fatalf("aetherdrive: branding dir: %v", err)
	}

	// Phase 4C: load (or first-boot generate) the master KEK before any
	// service that wraps per-file DEKs is constructed.
	keyMgr, err := cryptostream.LoadKeyManager(cfg.DataDir)
	if err != nil {
		log.Fatalf("aetherdrive: master key: %v", err)
	}
	log.Printf("aetherdrive: encryption at rest ready (key source: %s)", keyMgr.KeySource())

	settingsStore := store.New(handle.Read, handle.Write)
	authSvc := auth.NewService(handle.Read, handle.Write, settingsStore, cfg.DataDir)
	// Phase 11C: seal TOTP secrets at rest with the master KEK.
	authSvc.SetKeyManager(keyMgr)

	// Phase 6A: adaptive HDD/SSD storage profile (env STORAGE_PROFILE + the
	// live admin `storage_profile` setting override) and the dual-role
	// notification center injected into every producing module.
	storageProfile := config.NewResolver(cfg.StorageProfile, cfg.DataDir, settingsStore)
	notifySvc := notifications.NewService(handle.Read, handle.Write)
	authSvc.SetNotifier(notifySvc)

	// Phase 6A: live online users tracker — in-memory Touch on every
	// authenticated request; users.last_seen_at flushed at most 1×/60 s.
	presence := auth.NewPresence(func(userID, now string) {
		if err := authSvc.TouchLastSeen(context.Background(), userID, now); err != nil {
			log.Printf("aetherdrive: presence flush failed: %v", err)
		}
	})
	authSvc.SetPresence(presence)

	// Phase 2/4C file engine: files ← tags (list embeds) ← uploads (finalize).
	filesSvc := files.NewService(handle.Read, handle.Write, settingsStore, cfg.DataDir, keyMgr)
	foldersSvc := folders.NewService(handle.Read, handle.Write, settingsStore)
	tagsSvc := tags.NewService(handle.Read, handle.Write)
	filesSvc.SetTagLister(tagsSvc)
	uploadsSvc := uploads.NewService(handle.Read, handle.Write, filesSvc, cfg.DataDir, settingsStore, keyMgr, storageProfile)
	uploadsSvc.SetNotifier(notifySvc)
	adminSvc := admin.NewService(handle.Read, handle.Write, authSvc, filesSvc, settingsStore,
		cfg.DataDir, cfg.DevMode, cfg.MaxWorkers, keyMgr)
	adminSvc.SetNotifier(notifySvc)
	adminSvc.SetStorageProfile(storageProfile)

	// Phase 5B versions engine: snapshots + retention pruning + instant
	// restore. Injected into the files service as the VersionArchiver seam.
	versionsSvc := versions.NewService(handle.Read, handle.Write, settingsStore, cfg.DataDir, keyMgr, filesSvc)
	filesSvc.SetVersionArchiver(versionsSvc)

	// Phase 5B native WebDAV server for desktop/mobile sync clients.
	webdavH := webdav.NewHandler(authSvc, filesSvc)
	// Phase 11C: app-password revocation invalidates the WebDAV cred cache.
	authSvc.SetCredentialRevoker(webdavH.InvalidateCreds)

	// Phase 5A sharing engine: public links, internal grants, live download
	// analytics, and File Drop uploads into the owner's folder.
	sharesSvc := shares.NewService(handle.Read, handle.Write, settingsStore, cfg.DataDir, keyMgr, filesSvc)
	sharesSvc.SetNotifier(notifySvc)
	// Inject the live share counters so GET /auth/privacy reports real data.
	authSvc.SetShareCounter(sharesSvc)

	// DEV_MODE (00_AI_RULES.md §10): guarantee the permanent dev admin
	// account exists before any request is served. Failures are logged,
	// never fatal — the server must still start.
	if cfg.DevMode {
		if err := authSvc.EnsureDevAdmin(context.Background()); err != nil {
			log.Printf("aetherdrive: DEV_MODE admin bootstrap failed: %v", err)
		} else {
			log.Printf("aetherdrive: DEV_MODE=on — dev admin '%s' ensured (%s)",
				auth.DevAdminUsername, auth.DevAdminEmail)
		}
	}

	// 10 req/min per IP on the credential endpoints (login/register).
	authLimiter := middleware.NewRateLimiter(10)

	mux := buildMux(cfg, handle, authSvc, adminSvc, filesSvc, foldersSvc, uploadsSvc, tagsSvc, sharesSvc, versionsSvc, webdavH, authLimiter, notifySvc, storageProfile, presence)

	spa, err := web.Handler()
	if err != nil {
		log.Fatalf("aetherdrive: embed frontend: %v (run 'make build' first)", err)
	}
	mux.Handle("/", spa)

	// Phase 7: Recover is the outermost middleware — catches all panics
	// and returns clean JSON 500 envelopes without crashing the server.
	handler := middleware.Recover(
		middleware.Logging(
			middleware.SecurityHeaders(
				middleware.BodyLimit(mux),
			),
		),
	)

	// Service lifetime context: cancelled at shutdown; feeds the single
	// bounded upload-reaper goroutine (documented §4 exception).
	svcCtx, cancelSvc := context.WithCancel(context.Background())
	defer cancelSvc()
	uploads.StartCleanup(svcCtx, uploadsSvc)
	// Phase 6B: single daily DB snapshot worker (6h cadence check, 24h age
	// gate, backup_auto_daily setting) — bounded lifecycle goroutine (§4).
	admin.StartDailyBackup(svcCtx, adminSvc)
	// Phase 11C: auto-trash retention janitor (2 min after boot, then 6 h).
	files.StartTrashJanitor(svcCtx, filesSvc)
	// Phase 13: built-in update checker (first check 60s after boot, then 12h).
	admin.StartUpdateChecker(svcCtx, adminSvc)

	// 00_AI_RULES.md §9: bind 0.0.0.0 by default so LAN devices reach the
	// server through WSL port forwarding (HOST/PORT env-overridable).
	srv := &http.Server{
		Addr:              cfg.Host + ":" + strconv.Itoa(cfg.Port),
		Handler:           handler,
		ReadHeaderTimeout: 15 * time.Second,
		// No short global ReadTimeout/WriteTimeout: multi-GB chunk uploads
		// and downloads are the workload. Per-chunk caps come from
		// http.MaxBytesReader; per-request deadlines via ResponseController.
		IdleTimeout:    120 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	go func() {
		log.Printf("aetherdrive: listening on %s (data=%s, workers=%d, chunk=%dMB, dev_mode=%v)",
			srv.Addr, cfg.DataDir, cfg.MaxWorkers, cfg.ChunkSizeMB, cfg.DevMode)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("aetherdrive: server: %v", err)
		}
	}()

	// Phase 7: Graceful shutdown on SIGINT/SIGTERM via signal.NotifyContext.
	// On signal: stop accepting new connections, drain in-flight requests
	// (20s timeout for uploads/downloads), stop background workers, run final
	// WAL checkpoint, and close both DB pools cleanly.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()
	log.Println("aetherdrive: shutting down (SIGINT/SIGTERM received)")

	// Cancel service context to stop background workers (upload reaper,
	// daily backup scheduler, presence flusher, hash queue).
	cancelSvc()

	// Drain in-flight HTTP requests with 20-second timeout for clean finish.
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("aetherdrive: server shutdown error: %v", err)
	}

	// Final WAL checkpoint: flush all pending WAL frames to the main database.
	// This ensures the WAL file doesn't grow unbounded and all data is persisted.
	if _, err := handle.Write.ExecContext(shutdownCtx, "PRAGMA wal_checkpoint(TRUNCATE);"); err != nil {
		log.Printf("aetherdrive: final WAL checkpoint failed: %v", err)
	}

	// Close both database pools cleanly.
	if err := handle.Close(); err != nil {
		log.Printf("aetherdrive: database close error: %v", err)
	}

	log.Println("aetherdrive: shutdown complete — exiting with code 0")
}
