// Package health exposes GET /api/v1/health — server liveness plus the
// runtime telemetry needed to verify the dual-core memory budget.
package health

import (
	"context"
	"database/sql"
	"net/http"
	"runtime"
	"time"

	"aetherdrive/internal/config"
	"aetherdrive/internal/db"
	"aetherdrive/internal/pkg/response"
	"aetherdrive/web"
)

// Version is the AetherDrive runtime release stamped for v1.1.0 (Phase 11C).
const Version = "1.1.0"

var startedAt = time.Now()

// Payload is the data half of the health envelope.
type Payload struct {
	Status     string  `json:"status"`
	Version    string  `json:"version"`
	BuildTime  string  `json:"build_time"`
	GoVersion  string  `json:"go_version"`
	WALMode    bool    `json:"wal_mode"`
	MemAllocMB float64 `json:"mem_alloc_mb"`
	MemSysMB   float64 `json:"mem_sys_mb"`
	Goroutines int     `json:"goroutines"`
	CPUCount   int     `json:"cpu_count"`
	UptimeSecs int64   `json:"uptime_secs"`
	// Phase 6A adaptive HDD/SSD storage profile telemetry.
	StorageProfile         string `json:"storage_profile"`
	StorageProfileMode     string `json:"storage_profile_mode"`
	RecommendedChunkMB     int    `json:"recommended_chunk_mb"`
	RecommendedConcurrency int    `json:"recommended_concurrency"`
}

// Handler serves GET /api/v1/health.
type Handler struct {
	DB      *sql.DB
	profile *config.Resolver // Phase 6A adaptive storage profile (may be nil)
}

// New creates the health handler.
func New(handle *sql.DB, profile *config.Resolver) *Handler {
	return &Handler{DB: handle, profile: profile}
}

// ServeHTTP implements http.Handler.
func (h *Handler) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		response.Fail(w, 405, "bad_request", "method not allowed")
		return
	}

	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	walMode, walErr := db.WALMode(h.DB)
	if walErr != nil {
		walMode = false
	}

	var profileName, profileMode string
	var chunkMB, concurrency int
	if h.profile != nil {
		pf := h.profile.Get(context.Background())
		profileName, profileMode, chunkMB, concurrency = pf.Name, pf.Mode, pf.RecommendedChunkMB, pf.RecommendedConcurrency
	} else {
		profileName, profileMode, chunkMB, concurrency = "ssd", "auto", 8, 2
	}

	p := Payload{
		Status:             "ok",
		StorageProfile:     profileName,
		StorageProfileMode: profileMode,
		RecommendedChunkMB: chunkMB,
		RecommendedConcurrency: concurrency,
		Version:            Version,
		BuildTime:          buildTime(),
		GoVersion:          runtime.Version(),
		WALMode:            walMode,
		MemAllocMB:         round1(float64(mem.Alloc) / (1024 * 1024)),
		MemSysMB:           round1(float64(mem.Sys) / (1024 * 1024)),
		Goroutines:         runtime.NumGoroutine(),
		CPUCount:           runtime.NumCPU(),
		UptimeSecs:         int64(time.Since(startedAt).Seconds()),
	}
	response.OK(w, p)
}

func buildTime() string {
	if web.BuildTime != "" && web.BuildTime != "unknown" {
		return web.BuildTime
	}
	return startedAt.UTC().Format(time.RFC3339)
}

func round1(f float64) float64 {
	return float64(int(f*10+0.5)) / 10
}
