// Package config loads runtime configuration from environment variables
// with safe defaults for a low-resource dual-core deployment.
package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config holds all runtime settings for the AetherDrive server.
type Config struct {
	Host        string // bind address — 0.0.0.0 so LAN devices can reach it (00_AI_RULES.md §9)
	Port        int    // HTTP listen port
	DataDir     string // root data directory (db + storage)
	MaxWorkers  int    // bounded background worker pool size
	ChunkSizeMB int    // resumable upload chunk size in MB
	DevMode     bool   // dev-phase helpers: permanent admin/aetherdrive-local bootstrap (00_AI_RULES.md §10)
	// StorageProfile is the adaptive I/O mode: "auto" | "hdd" | "ssd".
	StorageProfile string
	// TrustProxy makes ClientIP honor X-Forwarded-For / X-Real-IP. Default
	// false so a direct-LAN attacker cannot spoof headers to bypass lockout.
	TrustProxy bool
}

// Default returns the standard configuration: HOST=0.0.0.0, PORT=8080,
// DATA_DIR=./data, MAX_WORKERS=1, CHUNK_SIZE_MB=8, DEV_MODE=true.
func Default() Config {
	return Config{
		Host:           "0.0.0.0",
		Port:           8080,
		DataDir:        "./data",
		MaxWorkers:     1,
		ChunkSizeMB:    8,
		DevMode:        true,
		StorageProfile: ModeAuto,
	}
}

// Load reads environment variables and overlays them on the defaults.
// Invalid values fall back to defaults rather than crashing the server.
func Load() Config {
	c := Default()
	if v := os.Getenv("HOST"); v != "" {
		c.Host = v
	}
	if v := os.Getenv("DEV_MODE"); v != "" {
		c.DevMode = v == "1" || strings.EqualFold(v, "true") || strings.EqualFold(v, "yes")
	}
	if v := os.Getenv("PORT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n < 65536 {
			c.Port = n
		}
	}
	if v := os.Getenv("DATA_DIR"); v != "" {
		c.DataDir = v
	}
	if v := os.Getenv("MAX_WORKERS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			c.MaxWorkers = n
		}
	}
	if v := os.Getenv("CHUNK_SIZE_MB"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 128 {
			c.ChunkSizeMB = n
		}
	}
	if v := strings.ToLower(strings.TrimSpace(os.Getenv("STORAGE_PROFILE"))); v == ModeHDD || v == ModeSSD || v == ModeAuto {
		c.StorageProfile = v
	}
	if v := os.Getenv("TRUST_PROXY"); v != "" {
		c.TrustProxy = v == "1" || strings.EqualFold(v, "true") || strings.EqualFold(v, "yes")
	}
	return c
}

// DBPath returns the absolute path of the SQLite database file.
func (c Config) DBPath() string {
	return filepath.Join(c.DataDir, "aether.db")
}

// StorageDir returns the root of user blob storage.
func (c Config) StorageDir() string {
	return filepath.Join(c.DataDir, "storage", "users")
}
