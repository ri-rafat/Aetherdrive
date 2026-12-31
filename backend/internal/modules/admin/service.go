// Admin service core: construction and the live server overview. User
// administration lives in service_users.go, instance settings in
// service_settings.go. Business logic only; SQL lives in repo.go, HTTP in
// handler.go. User creation delegates to the auth module's service so both
// paths share validation, hashing, and storage provisioning (00_AI_RULES
// §1: modules interact through service symbols).
package admin

import (
	"context"
	"database/sql"
	"runtime"
	"sync"
	"time"

	"aetherdrive/internal/config"
	"aetherdrive/internal/db"
	"aetherdrive/internal/modules/auth"
	"aetherdrive/internal/modules/files"
	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/cryptostream"
	"aetherdrive/internal/pkg/diskfree"
	"aetherdrive/internal/pkg/notifier"
	"aetherdrive/internal/pkg/store"
)

var startedAt = time.Now()

// Service is the admin module's business-logic core.
type Service struct {
	repo       *Repo
	authSvc    *auth.Service
	filesSvc   *files.Service
	settings   *store.Store
	readDB     *sql.DB
	dataDir    string
	devMode    bool
	maxWorkers int
	keys       *cryptostream.KeyManager
	notify     notifier.Notifier // Phase 6A dual-role notification center
	profile    *config.Resolver  // Phase 6A adaptive HDD/SSD I/O profile
	backupMu   sync.Mutex        // Phase 6B: single-flight DB snapshot engine
	// Phase 13: in-memory update-check cache (12h TTL) + 30s force rate limit.
	updateMu        sync.Mutex
	updateCache     *UpdateStatus
	updateLastForce time.Time
}

// NewService builds the admin service. devMode/maxWorkers feed the
// Overview & Security Checks panel (00_AI_RULES.md §10).
func NewService(read, write *sql.DB, authSvc *auth.Service, filesSvc *files.Service, settings *store.Store, dataDir string, devMode bool, maxWorkers int, keys *cryptostream.KeyManager) *Service {
	return &Service{
		repo: NewRepo(read, write), authSvc: authSvc, filesSvc: filesSvc,
		settings: settings, readDB: read, dataDir: dataDir,
		devMode: devMode, maxWorkers: maxWorkers, keys: keys,
	}
}

// SetNotifier injects the Phase 6A notification service (optional).
func (s *Service) SetNotifier(n notifier.Notifier) { s.notify = n }

// SetStorageProfile injects the Phase 6A adaptive storage profile resolver.
func (s *Service) SetStorageProfile(p *config.Resolver) { s.profile = p }

// StorageProfileInfo is the resolved adaptive I/O profile for API payloads.
type StorageProfileInfo struct {
	StorageProfile     string `json:"storage_profile"`
	StorageProfileMode string `json:"storage_profile_mode"`
	RecommendedChunkMB int    `json:"recommended_chunk_mb"`
}

// storageProfileInfo resolves the live profile (SSD defaults when unset).
func (s *Service) storageProfileInfo(ctx context.Context) StorageProfileInfo {
	if s.profile == nil {
		return StorageProfileInfo{StorageProfile: "ssd", StorageProfileMode: "auto", RecommendedChunkMB: 8}
	}
	p := s.profile.Get(ctx)
	return StorageProfileInfo{
		StorageProfile: p.Name, StorageProfileMode: p.Mode, RecommendedChunkMB: p.RecommendedChunkMB,
	}
}

// ServerMetrics are the live server numbers for the overview panel.
type ServerMetrics struct {
	CPUCount       int     `json:"cpu_count"`
	MemAllocMB     float64 `json:"mem_alloc_mb"`
	MemSysMB       float64 `json:"mem_sys_mb"`
	Goroutines     int     `json:"goroutines"`
	UptimeSecs     int64   `json:"uptime_secs"`
	WALMode        bool    `json:"wal_mode"`
	DiskFreeBytes  int64   `json:"disk_free_bytes"`
	DiskTotalBytes int64   `json:"disk_total_bytes"`
}

// StorageSummary aggregates quota allocation vs actual usage.
type StorageSummary struct {
	AllocatedBytes int64 `json:"allocated_bytes"` // finite quotas only
	UsedBytes      int64 `json:"used_bytes"`
	UnlimitedUsers int   `json:"unlimited_users"`
}

// OverviewPayload is the GET /admin/overview response body.
type OverviewPayload struct {
	Server             ServerMetrics  `json:"server"`
	Users              UserCounts     `json:"users"`
	Storage            StorageSummary `json:"storage"`
	StorageProfileInfo                // Phase 6A: storage_profile, storage_profile_mode, recommended_chunk_mb
}

// Overview collects server metrics, user counts, and storage totals.
func (s *Service) Overview(ctx context.Context) (*OverviewPayload, error) {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	walMode, walErr := db.WALMode(s.readDB)
	if walErr != nil {
		walMode = false
	}
	diskFree, diskTotal, diskErr := diskfree.Statfs(s.dataDir)
	if diskErr != nil {
		diskFree, diskTotal = 0, 0 // UI renders "n/a" for zeros
	}

	counts, err := s.repo.CountUsers(ctx)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	allocated, used, unlimited, err := s.repo.StorageTotals(ctx)
	if err != nil {
		return nil, apierr.Internal(err)
	}

	// Phase 6A: deduplicated low-disk danger alert to every admin.
	if diskErr == nil && diskFree > 0 && diskFree < 2*1024*1024*1024 && s.notify != nil {
		s.notify.NotifyDeduplicated(ctx, notifier.Entry{
			Audience: "admin", Category: "system", Severity: "danger",
			Title:     "Low disk space",
			Body:      "The AetherDrive data disk has less than 2 GB of free space left.",
			ActionURL: "/admin/overview",
			DedupKey:  "disk_low",
		})
	}

	return &OverviewPayload{
		StorageProfileInfo: s.storageProfileInfo(ctx),
		Server: ServerMetrics{
			CPUCount:       runtime.NumCPU(),
			MemAllocMB:     round1(float64(mem.Alloc) / (1024 * 1024)),
			MemSysMB:       round1(float64(mem.Sys) / (1024 * 1024)),
			Goroutines:     runtime.NumGoroutine(),
			UptimeSecs:     int64(time.Since(startedAt).Seconds()),
			WALMode:        walMode,
			DiskFreeBytes:  diskFree,
			DiskTotalBytes: diskTotal,
		},
		Users: counts,
		Storage: StorageSummary{
			AllocatedBytes: allocated,
			UsedBytes:      used,
			UnlimitedUsers: unlimited,
		},
	}, nil
}

func round1(f float64) float64 { return float64(int(f*10+0.5)) / 10 }
