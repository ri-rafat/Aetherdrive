// Adaptive HDD/SSD storage profile (Phase 6A). Resolves an I/O profile from
// the STORAGE_PROFILE mode ("auto" | "hdd" | "ssd"): "auto" inspects the
// Linux /sys/block/<dev>/queue/rotational flag for the mount backing
// DATA_DIR ("1" → hdd, "0" → ssd; fallback "ssd" on non-Linux or virtual
// mounts). The resolved profile drives upload chunk sizing hints, stream
// buffer sizes, and background worker counts. Admins may override the mode
// at runtime through the `storage_profile` setting (Basic settings).
package config

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

// Storage profile modes.
const (
	ModeAuto = "auto"
	ModeHDD  = "hdd"
	ModeSSD  = "ssd"
)

// Resolved profile names.
const (
	ProfileHDD = "hdd"
	ProfileSSD = "ssd"
)

// Profile is the resolved adaptive I/O parameter set.
type Profile struct {
	Name                   string // "hdd" | "ssd"
	Mode                   string // "auto" | "hdd" | "ssd"
	RecommendedChunkMB     int
	RecommendedConcurrency int // parallel chunk uploads: 1 on HDD (no head thrash), 2 on SSD
	StreamBufferBytes      int
	MaxBackgroundWorkers   int
}

// ProfileFor returns the fixed parameter set for a resolved profile name.
func ProfileFor(name string) Profile {
	if name == ProfileHDD {
		// Mechanical platter: fewer head seeks, sustained sequential throughput.
		return Profile{Name: ProfileHDD, Mode: ModeAuto,
			RecommendedChunkMB: 16, RecommendedConcurrency: 1,
			StreamBufferBytes: 262144, MaxBackgroundWorkers: 1}
	}
	// NVMe / solid-state: smaller blocks, more parallel background work.
	return Profile{Name: ProfileSSD, Mode: ModeAuto,
		RecommendedChunkMB: 8, RecommendedConcurrency: 2,
		StreamBufferBytes: 65536, MaxBackgroundWorkers: 2}
}

// DetectRotational reports whether the disk backing dataDir is rotational
// (a mechanical HDD). Non-Linux and unreadable/virtual mounts fall back to
// false (SSD).
func DetectRotational(dataDir string) bool {
	if runtime.GOOS != "linux" {
		return false
	}
	dev := backingDevice(dataDir)
	if dev == "" {
		return false
	}
	// Partitions (sda1, nvme0n1p2) report the parent disk's flag.
	base := strings.TrimRight(dev, "0123456789")
	if base == "" || base == dev {
		base = dev
	}
	for _, cand := range []string{base, dev} {
		raw, err := os.ReadFile(filepath.Join("/sys/block", cand, "queue", "rotational"))
		if err != nil {
			continue
		}
		return strings.TrimSpace(string(raw)) == "1"
	}
	return false
}

// Resolve maps a mode ("auto"|"hdd"|"ssd") to a concrete profile.
func Resolve(mode, dataDir string) Profile {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case ModeHDD:
		p := ProfileFor(ProfileHDD)
		p.Mode = ModeHDD
		return p
	case ModeSSD:
		p := ProfileFor(ProfileSSD)
		p.Mode = ModeSSD
		return p
	default:
		name := ProfileSSD
		if DetectRotational(dataDir) {
			name = ProfileHDD
		}
		p := ProfileFor(name)
		p.Mode = ModeAuto
		return p
	}
}

// Resolver caches resolved profiles and applies the live admin setting
// override (`storage_profile`) on top of the env mode. Safe for concurrent
// use; the setting is re-read on every Get (one indexed SQL point lookup).
type Resolver struct {
	mu      sync.Mutex
	envMode string
	dataDir string
	setter  settingReader
	cache   map[string]Profile
}

// settingReader is the tiny slice of store.Store the resolver needs.
type settingReader interface {
	Setting(ctx context.Context, key string) (string, error)
}

// NewResolver builds a profile resolver. settings may be nil (env-only).
func NewResolver(envMode, dataDir string, settings settingReader) *Resolver {
	if strings.TrimSpace(envMode) == "" {
		envMode = ModeAuto
	}
	return &Resolver{envMode: strings.ToLower(envMode), dataDir: dataDir, setter: settings,
		cache: map[string]Profile{}}
}

// Get resolves the effective profile, honoring the admin setting override.
func (r *Resolver) Get(ctx context.Context) Profile {
	mode := r.envMode
	if r.setter != nil {
		// Only an EXPLICIT admin override (hdd/ssd) beats the env mode; the
		// seeded default 'auto' must never mask STORAGE_PROFILE=hdd|ssd.
		if v, err := r.setter.Setting(ctx, "storage_profile"); err == nil {
			if m := strings.ToLower(strings.TrimSpace(v)); m == ModeHDD || m == ModeSSD {
				mode = m
			}
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if p, ok := r.cache[mode]; ok {
		return p
	}
	p := Resolve(mode, r.dataDir)
	r.cache[mode] = p
	return p
}

// backingDevice finds the mount point containing path in /proc/mounts and
// returns its device basename ("" when unknown).
func backingDevice(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return ""
	}
	raw, err := os.ReadFile("/proc/mounts")
	if err != nil {
		return ""
	}
	bestMount, bestDev := "", ""
	for _, line := range strings.Split(string(raw), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || !strings.HasPrefix(fields[0], "/dev/") {
			continue
		}
		mount := fields[1]
		if len(abs) >= len(mount) && abs[:len(mount)] == mount && len(mount) > len(bestMount) {
			bestMount, bestDev = mount, fields[0]
		}
	}
	if bestDev == "" {
		return ""
	}
	return filepath.Base(bestDev)
}
