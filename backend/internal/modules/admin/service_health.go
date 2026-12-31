// Admin service, Overview & Security Checks: structured, actionable
// health checks in the Nextcloud spirit — SQLite WAL state, data-directory
// writability + free space, DEV_MODE warning, HTTPS advisory, last DB
// backup snapshot age, worker caps, and memory budget. Pure reads + one
// tiny probe file; no mutation of server state.
package admin

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"aetherdrive/internal/db"
	"aetherdrive/internal/pkg/diskfree"
)

// HealthStatus is the verdict of one check.
type HealthStatus = string

const (
	HealthOK    HealthStatus = "ok"
	HealthWarn  HealthStatus = "warn"
	HealthError HealthStatus = "error"
)

// HealthCheck is one actionable row of the overview panel.
type HealthCheck struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
	Detail string `json:"detail"`
	Action string `json:"action,omitempty"`
}

// HealthChecksPayload is the GET /admin/health-checks response body.
type HealthChecksPayload struct {
	Checks      []HealthCheck `json:"checks"`
	GeneratedAt string        `json:"generated_at"`
}

// HealthChecksInput carries request-scoped context (TLS state).
type HealthChecksInput struct {
	Secure bool // request arrived over HTTPS (or trusted X-Forwarded-Proto)
}

// HealthChecks runs every check and returns them in display order.
func (s *Service) HealthChecks(ctx context.Context, in HealthChecksInput) (*HealthChecksPayload, error) {
	checks := make([]HealthCheck, 0, 8)

	// 1 — SQLite WAL mode.
	wal, walErr := db.WALMode(s.readDB)
	switch {
	case walErr != nil:
		checks = append(checks, HealthCheck{"sqlite_wal", "SQLite WAL mode", HealthError,
			"could not read journal_mode: " + walErr.Error(), "restart the server and inspect data/aether.db"})
	case wal:
		checks = append(checks, HealthCheck{"sqlite_wal", "SQLite WAL mode", HealthOK,
			"WAL active — concurrent readers never block the single writer", ""})
	default:
		checks = append(checks, HealthCheck{"sqlite_wal", "SQLite WAL mode", HealthWarn,
			"database is not in WAL mode", "run PRAGMA journal_mode=WAL on data/aether.db"})
	}

	// 2 — data directory writable + free space.
	checks = append(checks, s.dataDirCheck())

	// 3 — DEV_MODE advisory (00_AI_RULES.md §10).
	if s.devMode {
		checks = append(checks, HealthCheck{"dev_mode", "Development mode", HealthWarn,
			"DEV_MODE=true — the permanent dev admin (admin/admin123) is enforced on every boot",
			"set DEV_MODE=false in production and remove the dev-admin bootstrap"})
	} else {
		checks = append(checks, HealthCheck{"dev_mode", "Development mode", HealthOK,
			"DEV_MODE=false — production posture", ""})
	}

	// 4 — HTTPS / reverse-proxy advisory.
	if in.Secure {
		checks = append(checks, HealthCheck{"https", "Transport security", HealthOK,
			"request arrived over HTTPS (or a trusted proxy declared it)", ""})
	} else {
		checks = append(checks, HealthCheck{"https", "Transport security", HealthWarn,
			"serving over plain HTTP — sessions and files are visible on the wire",
			"put AetherDrive behind an HTTPS reverse proxy (Caddy/Traefik/nginx) for LAN+ deployments"})
	}

	// 5 — last DB backup snapshot age.
	checks = append(checks, s.backupCheck())

	// 6 — bounded worker caps.
	checks = append(checks, HealthCheck{"worker_caps", "Worker caps", HealthOK,
		"MAX_WORKERS=" + itoa(s.maxWorkers) + ", ZIP streams capped at 2, read pool 8, single writer",
		""})

	// 7 — encryption at rest (Phase 4C master key posture).
	checks = append(checks, s.encryptionCheck())

	// 8 — memory budget.
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	allocMB := float64(mem.Alloc) / (1024 * 1024)
	status := HealthOK
	if allocMB > 150 {
		status = HealthWarn
	}
	checks = append(checks, HealthCheck{"memory", "Memory budget", status,
		"heap alloc " + formatMB(allocMB) + " (budget: 60 MB idle / ~150 MB under 30 streams)", ""})

	return &HealthChecksPayload{
		Checks:      checks,
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
	}, nil
}

// encryptionCheck verifies the master key is loaded with safe storage and
// reminds admins to back the key up separately from data/storage/.
func (s *Service) encryptionCheck() HealthCheck {
	const backupTip = "back up data/.master.key (or AETHER_MASTER_KEY) separately from data/storage/ — losing it makes encrypted files unrecoverable"
	if s.keys == nil || !s.keys.Loaded() {
		return HealthCheck{"encryption_at_rest", "Encryption at rest", HealthError,
			"master key is not loaded — encrypted files cannot be served",
			"set AETHER_MASTER_KEY (64-char hex) or ensure data/.master.key exists and is readable"}
	}
	if s.keys.KeySource() == "env" {
		return HealthCheck{"encryption_at_rest", "Encryption at rest", HealthOK,
			"master key loaded from AETHER_MASTER_KEY environment variable (AES-256-GCM, 64 KB chunks)",
			backupTip}
	}
	if !s.keys.KeyFileModeOK() {
		return HealthCheck{"encryption_at_rest", "Encryption at rest", HealthWarn,
			"master key loaded from data/.master.key but permissions are not 0600",
			"run chmod 600 data/.master.key and " + backupTip}
	}
	return HealthCheck{"encryption_at_rest", "Encryption at rest", HealthOK,
		"master key loaded from data/.master.key (0600) — AES-256-GCM 64 KB chunked encryption ready",
		backupTip}
}

// dataDirCheck probes writability with a tiny create/delete and reports
// free-space percentage from statfs.
func (s *Service) dataDirCheck() HealthCheck {
	probe := filepath.Join(s.dataDir, ".healthcheck-probe")
	if err := os.MkdirAll(s.dataDir, 0o755); err != nil {
		return HealthCheck{"data_dir", "Data directory", HealthError,
			"cannot create " + s.dataDir, "fix filesystem permissions"}
	}
	if err := os.WriteFile(probe, []byte("ok"), 0o644); err != nil {
		return HealthCheck{"data_dir", "Data directory", HealthError,
			"directory is not writable", "fix filesystem permissions"}
	}
	_ = os.Remove(probe)

	free, total, statErr := diskfree.Statfs(s.dataDir)
	if statErr != nil || total == 0 {
		return HealthCheck{"data_dir", "Data directory", HealthOK,
			"writable (free-space stats unavailable on this filesystem)", ""}
	}
	freePct := float64(free) / float64(total) * 100
	status := HealthOK
	if freePct < 10 {
		status = HealthWarn
	}
	if freePct < 5 {
		status = HealthError
	}
	return HealthCheck{"data_dir", "Data directory", status,
		formatMB(float64(free)/(1024*1024)) + " free (" + trimPct(freePct) + "% free)",
		warnIf(freePct < 10, "free disk space is low — prune data/tmp and old snapshots")}
}

// backupCheck finds the newest aether-*.db.gz snapshot and reports its age.
func (s *Service) backupCheck() HealthCheck {
	dirs := []string{
		filepath.Join(s.dataDir, "backup", "snapshots"),
		filepath.Join("backup", "snapshots"),
	}
	var newest time.Time
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !strings.HasPrefix(e.Name(), "aether-") || !strings.HasSuffix(e.Name(), ".db.gz") {
				continue
			}
			if fi, err := e.Info(); err == nil && fi.ModTime().After(newest) {
				newest = fi.ModTime()
			}
		}
	}
	if newest.IsZero() {
		return HealthCheck{"db_backup", "Database backups", HealthWarn,
			"no snapshot found in backup/snapshots/",
			"run backup/scripts/snapshot_db.sh (cron: daily)"}
	}
	age := time.Since(newest)
	status := HealthOK
	if age > 30*24*time.Hour {
		status = HealthError
	} else if age > 7*24*time.Hour {
		status = HealthWarn
	}
	return HealthCheck{"db_backup", "Database backups", status,
		"latest snapshot " + formatAge(age) + " ago", ""}
}

func warnIf(cond bool, msg string) string {
	if cond {
		return msg
	}
	return ""
}

func formatMB(mb float64) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.1f", mb), "0"), ".") + " MB"
}

func trimPct(p float64) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.1f", p), "0"), ".")
}

func formatAge(d time.Duration) string {
	switch {
	case d < time.Hour:
		return itoa(int(d.Minutes())) + "m"
	case d < 24*time.Hour:
		return itoa(int(d.Hours())) + "h"
	default:
		return itoa(int(d.Hours())/24) + "d"
	}
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	neg := i < 0
	if neg {
		i = -i
	}
	var b [20]byte
	pos := len(b)
	for i > 0 {
		pos--
		b[pos] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		pos--
		b[pos] = '-'
	}
	return string(b[pos:])
}
