<div align="center">

# AetherDrive

**Ultra-Lightweight Private Cloud — a full cloud drive in a single 12 MB binary.**

[![Release](https://img.shields.io/github/v/release/ri-rafat/Aetherdrive)](https://github.com/ri-rafat/Aetherdrive/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.23-00ADD8?logo=go)](https://go.dev)
[![Platform](https://img.shields.io/badge/platform-Linux%20amd64%20%2F%20arm64-blue)](#one-command-linux-install)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker)](https://docs.docker.com/compose/)
[![Encryption](https://img.shields.io/badge/AES--256--GCM-encrypted-0D9488)](#security)

One static Go binary, an embedded React SPA, SQLite WAL, and a zero-RAM
streaming file engine designed for dual-core servers and files up to 50 GB+ —
no PHP, no MySQL, no Redis, no Node runtime in production.

![AetherDrive files workspace in light mode](docs/screenshots/workspace-light.png)

[Features](#features) · [Benchmarks](#benchmarks) · [1-Command Install](#one-command-linux-install) · [Docker](#docker-compose-quickstart) · [Screenshots](#screenshots) · [Security](#security)

</div>

<a id="screenshots"></a>

## Screenshots

| Light workspace | Dark workspace |
| --- | --- |
| <img src="docs/screenshots/workspace-light.png" width="640" alt="AetherDrive files workspace in light mode"> | <img src="docs/screenshots/workspace-dark.png" width="640" alt="AetherDrive files workspace in dark mode"> |
| <sub><b>Files workspace · Light mode</b> — Emerald Cloud theme, folders, Quick Access and starred items.</sub> | <sub><b>Files workspace · Dark mode</b> — calm tinted-charcoal canvas, same curved shell.</sub> |

| Cloud Vault login | Branded public share |
| --- | --- |
| <img src="docs/screenshots/login-vault.png" width="640" alt="AetherDrive Cloud Vault login page"> | <img src="docs/screenshots/public-share.png" width="640" alt="AetherDrive branded public share page"> |
| <sub><b>Zero-scroll Cloud Vault login</b> — live AES-256 vault artwork and a floating curved card.</sub> | <sub><b>Public share page</b> — host bar, sharer branding, download card and the permanent About bar.</sub> |

<a id="benchmarks"></a>

## Why AetherDrive? Benchmarks & comparison

| Metric | AetherDrive | Typical heavy PHP / stack cloud |
| --- | --- | --- |
| Idle heap allocation | **0.5 MB** | hundreds of MB (interpreter + framework per request) |
| RSS during a 48 MB upload | **13–14 MB** | full file buffered in RAM / temp |
| HDD sequential upload | **3.4× faster** than the generic baseline (adaptive direct-offset engine) | merge-pass writes double the I/O |
| Concurrent encrypted transfers | **30/30** completed | — |
| SQLite lock errors under 30 concurrent writers | **0** | frequent `database is locked` |
| Deployment footprint | **single ~12 MB binary** (SPA embedded) | multi-service stack, runtime, extensions |
| UI verification | **458/458** real-Chromium DOM checks | — |

Zero PHP/MySQL/Redis stack — one binary, one SQLite database, done.

<a id="features"></a>

## Features

- **Encryption at rest** — per-file AES-256-GCM with a master KEK (`AETHER_MASTER_KEY` or `data/.master.key`, mode `0600`); keys never leave your server. **Selective compression** keeps incompressible data stored, not inflated.
- **Adaptive HDD/SSD storage engine** — `STORAGE_PROFILE=auto|hdd|ssd` tunes chunking and write patterns per device type, keeping streaming uploads zero-fragmentation on spinning disks.
- **Direct-offset uploads** — one `.part` file per upload, streaming `WriteAt` at 32 KB, instant O(1) rename commit; no merge pass and no doubled disk usage. Resumable via `/api/v1/uploads/{id}/status`.
- **Batch folder upload** — whole-folder batches with structure preserved, plus browser-generated **client WebP thumbnails** (zero server CPU).
- **Zero-RAM downloads** — Range-aware streaming, **zero-CPU `zip.Store` streaming** bulk ZIP export for mixed files and folders, and a streaming media pipeline that never loads whole files into memory.
- **Zero-load media player** — images and video preview straight from the stream (`206` partial content) with no full-file buffering.
- **Dual-mode Forgot Password** — email reset links through your own SMTP server, or admin-issued one-time reset links that work with no mail server at all.
- **Native WebDAV** — connect desktop and mobile clients directly; file operations mirror the web app, and overwritten files keep their previous versions.
- **File versioning** — restore or download any previous version from *Details → Versions*, with admin-managed retention.
- **TOTP 2FA + WebDAV App Passwords** — RFC 6238 two-factor auth with backup codes, and revocable per-device app passwords for sync clients.
- **3-layer public sharing** — host bar, sharer branding strip, and a permanent About bar; optional passwords, expiry dates, download limits, upload-only file drops, and after-download notes.
- **Built-in update checker** — background GitHub release checks, an *About → Software updates* panel with one-command Linux/Docker update commands, and a deduplicated admin notification when a new version is available.
- **Installable PWA** — zero-load app shell with offline-capable navigation.
- **Disaster Restore** — verified, guarded restore of gzipped SQLite snapshots (see below).
- **Hardened by default** — `nosniff`, CSP-sandboxed inline previews forced to attachment, 2 MB JSON body cap, filename traversal rejection, 512 MB disk safety floor, 5-session cap, ULID blob names (`0640`), and hard quotas.
- **Configurable auto-Trash retention** (default 30 days) with an on-demand purge.

## One-command Linux install

Debian, Ubuntu, Fedora, Rocky/RHEL, and Arch Linux (x86_64 + arm64):

```bash
curl -fsSL https://raw.githubusercontent.com/ri-rafat/Aetherdrive/main/deploy/install.sh | sudo bash
```

The installer auto-detects architecture, downloads the latest
`aetherdrive-<tag>-linux-<arch>` release asset **and verifies its SHA-256
checksum against `SHA256SUMS.txt`** before installing, creates an unprivileged
`aetherdrive` user, prepares `/var/lib/aetherdrive/data`, writes
`/etc/aetherdrive/aetherdrive.env` with `DEV_MODE=false` and
`STORAGE_PROFILE=auto`, installs a hardened systemd unit
(`ProtectSystem=strict`, `PrivateTmp=true`, `NoNewPrivileges=true`), starts
the service, and verifies `/api/v1/health`.

Offline / LAN server with a prebuilt binary:

```bash
sudo bash deploy/install.sh --local /path/to/aetherdrive-server
```

Uninstall (data kept by default):

```bash
sudo bash deploy/install.sh --uninstall          # keeps /var/lib/aetherdrive
sudo bash deploy/install.sh --uninstall --purge  # deletes data too
```

## One-command update

Already installed? Update in place — the service stops briefly, **only the
binary is atomically replaced**, and `/var/lib/aetherdrive` data,
`data/.master.key`, and `/etc/aetherdrive/aetherdrive.env` are preserved
untouched, then the service restarts and health is verified:

```bash
curl -fsSL https://raw.githubusercontent.com/ri-rafat/Aetherdrive/main/deploy/install.sh | sudo bash -s -- --update
```

Pin a specific version with `--version vX.Y.Z` (e.g. `sudo bash deploy/install.sh --update --version v1.1.1`).
AetherDrive also checks for new releases in the background (first check 60s
after boot, then every 12h; `UPDATE_CHECK_DISABLED=true` opts out,
`UPDATE_CHECK_URL` overrides the endpoint) and alerts admins in-app — see
**About AetherDrive → Software updates** for the current/latest versions and
copyable update commands.

## Docker Compose quickstart

```bash
git clone https://github.com/ri-rafat/Aetherdrive.git
cd Aetherdrive
docker compose up -d --build
# → http://localhost:8080
```

Update a Docker deployment with:

```bash
docker compose pull && docker compose up -d
```

Data (SQLite database, encrypted blobs, master key) persists in `./data`. Set `AETHER_MASTER_KEY` in `docker-compose.yml` to supply the 64-char hex KEK from your secret manager, and put Caddy/Nginx/Traefik in front for HTTPS.

## Backup & restore

Online database snapshot without stopping the server:

```bash
bash backup/scripts/snapshot_db.sh
```

A complete backup is three things:

1. the SQLite snapshot (or `data/aether.db` when stopped),
2. `data/storage/` — encrypted file blobs,
3. `data/.master.key` (or your `AETHER_MASTER_KEY`).

**Back up the master key separately** (a sealed offline copy or secret manager) and never commit it. Database snapshots alone cannot restore encrypted files without the key.

## HTTPS Deployment (Caddy / Nginx)

Production-hardened reverse-proxy templates live in `deploy/`:

- **`deploy/Caddyfile`** — automatic Let's Encrypt HTTPS for `cloud.example.com`,
  `flush_interval -1` (zero buffering for HTTP 206 streaming, multi-GB uploads,
  ZIP downloads, and WebDAV), and `encode` exclusions for already-compressed
  streams. Install to `/etc/caddy/Caddyfile`, reload Caddy, and set
  `TRUST_PROXY=true` in `/etc/aetherdrive/aetherdrive.env`.
- **`deploy/nginx.conf`** — TLS server block with `client_max_body_size 0;`,
  `proxy_request_buffering off;`, `proxy_buffering off;`, 3600s read/send
  timeouts, proper `Host` / `X-Real-IP` / `X-Forwarded-For` /
  `X-Forwarded-Proto` headers, and WebDAV method passthrough (`PROPFIND`,
  `MKCOL`, `MOVE`, `COPY`, `LOCK`, `UNLOCK`).

In both cases AetherDrive keeps listening on `127.0.0.1:8080`; only the proxy
is exposed on ports 80/443.

## Disaster Restore (`scripts/restore-backup.sh`)

Restore a gzipped SQLite snapshot created by `Administration > Backups`:

```bash
bash scripts/restore-backup.sh /path/to/aetherdrive-db-YYYYMMDD-HHMMSS.db.gz ./data
# If a server still holds the data dir and you really need to override:
bash scripts/restore-backup.sh --force <backup.db.gz> ./data
```

The tool validates `gzip -t`, the `SQLite format 3` header, and
`PRAGMA integrity_check` **before** touching live data. It refuses to run while
an `aetherdrive-server` process is using that `data_dir` (unless `--force`),
saves an automatic `aether.db.pre-restore-<ts>` safety copy, removes stale
`-wal` / `-shm` files, atomically swaps in the verified snapshot (mode `640`),
and prints next steps.

After restoring, confirm `data/.master.key` (or `AETHER_MASTER_KEY`) matches the
backup and that `data/storage/` holds the matching encrypted blobs. The server
runs migrations automatically on boot.

<a id="security"></a>

## Security

- **AES-256-GCM at rest** for every file blob, keyed by a per-server master KEK that never leaves your machine (`AETHER_MASTER_KEY` in your secret manager, or `data/.master.key` — back it up separately, never commit it).
- **Hardened HTTP defaults** — `nosniff`, strict CSP with sandboxed inline previews forced to attachment disposition, 2 MB JSON body cap, filename-traversal rejection, and a 512 MB disk safety floor.
- **Account protection** — TOTP 2FA with backup codes, login lockout/rate-limiting, a 5-session cap, and revocable WebDAV app passwords per device.
- **Least-privilege service** — the installer creates an unprivileged user with a `ProtectSystem=strict`, `PrivateTmp=true`, `NoNewPrivileges=true` systemd unit.

Please report vulnerabilities privately — see [SECURITY.md](SECURITY.md). Never open a public issue for a security flaw.

## Environment variables

| Variable | Default | Notes |
| --- | --- | --- |
| `HOST` | `0.0.0.0` | Bind address |
| `PORT` | `8080` | HTTP port |
| `DATA_DIR` | `./data` | SQLite DB, storage blobs, tmp, branding |
| `STORAGE_PROFILE` | `auto` | `auto` \| `hdd` \| `ssd` |
| `DEV_MODE` | `true` (code default) | `true` bootstraps `admin`/`admin123`; **set `false` in production** |
| `MAX_WORKERS` | `1` | Bounded background worker count |
| `CHUNK_SIZE_MB` | `8` | Default upload chunk hint |
| `AETHER_MASTER_KEY` | generated | 64-char hex master KEK (optional override) |
| `UPDATE_CHECK_URL` | GitHub latest release | Override update-check endpoint (testing/self-hosted mirror) |
| `UPDATE_CHECK_DISABLED` | `false` | `true` disables background update checks |

## Development

```bash
# Frontend
cd frontend && npm install && npx tsc --noEmit && npm run build
rm -rf backend/web/dist && cp -r frontend/dist backend/web/dist

# Backend — static linux/amd64 binary with the SPA embedded
cd backend && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath \
  -ldflags "-X aetherdrive/web.BuildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  -o ../bin/aetherdrive-server ./cmd/server

# Local run
HOST=0.0.0.0 PORT=8080 DEV_MODE=true ./bin/aetherdrive-server

# Verification
cd backend && go vet ./... && CGO_ENABLED=1 go test -race ./...
```

Pushing a `v*` tag triggers the GitHub Actions release workflow, which builds
both binaries, generates `SHA256SUMS.txt`, and publishes a GitHub Release.

## Author & support

**Rafat · Plusweb solution ltd** — Creator & Lead Maintainer.
Support: [rafatk302@gmail.com](mailto:rafatk302@gmail.com) ·
Issues: [github.com/ri-rafat/Aetherdrive/issues](https://github.com/ri-rafat/Aetherdrive/issues) ·
Security reports: see [SECURITY.md](SECURITY.md).

## License

MIT License — see [LICENSE](LICENSE). Contributions welcome: see [CONTRIBUTING.md](CONTRIBUTING.md).
