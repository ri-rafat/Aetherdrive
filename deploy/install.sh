#!/usr/bin/env bash
# AetherDrive universal Linux one-command installer & updater.
# Supports Debian, Ubuntu, Fedora, Rocky/RHEL, and Arch Linux on x86_64/arm64.
#
#   Fresh install (GitHub Releases):
#     curl -fsSL https://raw.githubusercontent.com/ri-rafat/Aetherdrive/main/deploy/install.sh | sudo bash
#   In-place update (preserves data, .master.key, and env file):
#     curl -fsSL https://raw.githubusercontent.com/ri-rafat/Aetherdrive/main/deploy/install.sh | sudo bash -s -- --update
#   Specific version:
#     sudo bash deploy/install.sh --version v1.1.0 [--update]
#   Local prebuilt binary (offline / LAN server):
#     sudo bash deploy/install.sh --local /path/to/aetherdrive-server
#   Uninstall (keeps data unless --purge):
#     sudo bash deploy/install.sh --uninstall [--purge]
#
# ENCRYPTION KEY BACKUP (Phase 4C — CRITICAL):
#   AetherDrive encrypts files at rest with AES-256-GCM using a master KEK.
#   On first boot it creates ${DATA_DIR}/data/.master.key with mode 0600, or
#   you may set AETHER_MASTER_KEY (64-char hex) in /etc/aetherdrive/aetherdrive.env.
#   BACK UP THIS KEY SEPARATELY FROM data/storage/ (e.g. a sealed offline
#   backup or secret manager) and NEVER commit it to version control.
#   Losing the master key makes every encrypted file permanently unrecoverable;
#   DB snapshots alone are not enough to restore encrypted files.
set -euo pipefail

REPO="ri-rafat/Aetherdrive"
AETHERDRIVE_REPO="${AETHERDRIVE_REPO:-ri-rafat/Aetherdrive}"
BIN_PATH="/usr/local/bin/aetherdrive-server"
SERVICE_USER="aetherdrive"
DATA_ROOT="/var/lib/aetherdrive"
DATA_DIR="${DATA_ROOT}/data"
ENV_DIR="/etc/aetherdrive"
ENV_FILE="${ENV_DIR}/aetherdrive.env"
UNIT_PATH="/etc/systemd/system/aetherdrive.service"
PORT="8080"
LOCAL_BIN=""
TMP_BIN=""
MODE="install"
PURGE=0
VERSION=""

log()  { printf '\033[1;36m[aetherdrive]\033[0m %s\n' "$*"; }
warn() { printf '\033[1;33m[aetherdrive]\033[0m %s\n' "$*" >&2; }
die()  { printf '\033[1;31m[aetherdrive]\033[0m %s\n' "$*" >&2; exit 1; }

usage() {
  cat <<'EOF'
Usage: install.sh [--update] [--version vX.Y.Z] [--local /path/to/aetherdrive-server] [--uninstall] [--purge]
  --update       In-place update: stop service, atomically replace only the
                 binary, restart, verify health. Data, .master.key, and
                 /etc/aetherdrive/aetherdrive.env are preserved untouched.
  --version TAG  Install/update to a specific release tag (e.g. v1.1.0);
                 default is the latest GitHub release.
  --local PATH   Install a prebuilt binary already on this machine
  --uninstall    Remove the service, binary, and config (keeps data)
  --purge        With --uninstall: also delete /var/lib/aetherdrive data
EOF
}

while [ $# -gt 0 ]; do
  case "$1" in
    --update) MODE="update"; shift ;;
    --version) [ $# -ge 2 ] || die "--version needs a tag (e.g. v1.1.0)"; VERSION="$2"; shift 2 ;;
    --local) [ $# -ge 2 ] || die "--local needs a path"; LOCAL_BIN="$2"; shift 2 ;;
    --uninstall) MODE="uninstall"; shift ;;
    --purge) PURGE=1; shift ;;
    -h|--help) usage; exit 0 ;;
    *) die "unknown argument: $1" ;;
  esac
done

[ "$(id -u)" -eq 0 ] || die "run as root (use sudo)"

detect_distro() {
  if [ -r /etc/os-release ]; then
    # shellcheck disable=SC1091
    . /etc/os-release
    echo "${ID:-unknown} ${ID_LIKE:-}"
  else
    echo "unknown"
  fi
}

detect_arch() {
  case "$(uname -m)" in
    x86_64|amd64) echo "amd64" ;;
    aarch64|arm64) echo "arm64" ;;
    *) die "unsupported CPU architecture: $(uname -m)" ;;
  esac
}

need_tool() {
  command -v "$1" >/dev/null 2>&1 || die "required tool not found: $1"
}

install_deps() {
  local distro="$1"
  case "$distro" in
    *debian*|*ubuntu*)
      export DEBIAN_FRONTEND=noninteractive
      apt-get update -qq
      apt-get install -y -qq curl ca-certificates coreutils >/dev/null
      ;;
    *fedora*|*rhel*|*centos*|*rocky*|*almalinux*)
      dnf install -y -q curl ca-certificates coreutils >/dev/null
      ;;
    *arch*)
      pacman -Sy --noconfirm --needed curl ca-certificates coreutils >/dev/null
      ;;
    *)
      warn "unrecognised distro ($distro); assuming curl is installed"
      ;;
  esac
}

remove_all() {
  log "Stopping and disabling service..."
  systemctl disable --now aetherdrive.service 2>/dev/null || true
  rm -f "$UNIT_PATH"
  systemctl daemon-reload 2>/dev/null || true
  rm -f "$BIN_PATH"
  rm -rf "$ENV_DIR"
  if id "$SERVICE_USER" >/dev/null 2>&1; then
    userdel "$SERVICE_USER" 2>/dev/null || true
  fi
  if [ "$PURGE" -eq 1 ]; then
    log "Purging all data under $DATA_ROOT ..."
    rm -rf "$DATA_ROOT"
  else
    log "Data preserved at $DATA_ROOT (use --purge to delete)."
  fi
  log "Uninstall complete."
}

if [ "$MODE" = "uninstall" ]; then
  remove_all
  exit 0
fi

DISTRO="$(detect_distro)"
ARCH="$(detect_arch)"
log "Detected distro: ${DISTRO%% *} · arch: ${ARCH} · mode: ${MODE}"

resolve_tag() {
  if [ -n "$VERSION" ]; then
    case "$VERSION" in
      v*) printf '%s' "$VERSION" ;;
      *) printf 'v%s' "$VERSION" ;;
    esac
    return 0
  fi
  local json tag
  json="$(curl -fsSL -H 'User-Agent: AetherDrive-Installer' \
    "https://api.github.com/repos/ri-rafat/Aetherdrive/releases/latest")" \
    || die "failed to query latest release from https://api.github.com/repos/ri-rafat/Aetherdrive/releases/latest"
  tag="$(printf '%s' "$json" | grep '"tag_name"' | head -n 1 | sed -E 's/.*"tag_name"[[:space:]]*:[[:space:]]*"([^"]+)".*/\1/' || true)"
  [ -n "$tag" ] || die "could not determine latest release tag"
  printf '%s' "$tag"
}

download_release_binary() {
  local tag asset base sums_file bin_file expected actual
  tag="$(resolve_tag)"
  # TAG kept in globals for clarity/logging; asset uses the resolved tag.
  TAG="$tag"
  asset="aetherdrive-${TAG}-linux-${ARCH}"
  base="https://github.com/${AETHERDRIVE_REPO}/releases/download/${TAG}"
  log "Release ${TAG}: downloading ${asset} from ${base}/${asset}"
  bin_file="$(mktemp)"
  sums_file="$(mktemp)"
  if ! curl -fsSL "${base}/${asset}" -o "$bin_file"; then
    rm -f "$bin_file" "$sums_file"
    die "download failed for ${asset}. Publish a release asset '${asset}', or use --local <binary>."
  fi
  if ! curl -fsSL "${base}/SHA256SUMS.txt" -o "$sums_file"; then
    rm -f "$bin_file" "$sums_file"
    die "download failed for SHA256SUMS.txt — refusing to install an unverified binary."
  fi
  need_tool sha256sum
  expected="$(awk -v f="$asset" '$2 == f || $2 == "*" f { print $1; exit }' "$sums_file")"
  [ -n "$expected" ] || die "SHA256SUMS.txt has no entry for ${asset} — refusing to install."
  actual="$(sha256sum "$bin_file" | awk '{ print $1 }')"
  rm -f "$sums_file"
  if [ "$actual" != "$expected" ]; then
    rm -f "$bin_file"
    die "SHA-256 checksum mismatch for ${asset} (want ${expected}, got ${actual}) — refusing to install."
  fi
  log "SHA-256 checksum verified for ${asset}"
  printf '%s' "$bin_file"
}

if [ -n "$LOCAL_BIN" ]; then
  [ -f "$LOCAL_BIN" ] || die "local binary not found: $LOCAL_BIN"
else
  need_tool curl
  if ! command -v curl >/dev/null 2>&1; then
    install_deps "$DISTRO" || true
  fi
  LOCAL_BIN="$(download_release_binary)"
  TMP_BIN="$LOCAL_BIN"
fi

cleanup_tmp() {
  if [ -n "${TMP_BIN:-}" ]; then rm -f "$TMP_BIN"; fi
}

wait_for_health() {
  local i
  log "Waiting for health check on http://127.0.0.1:${PORT}/api/v1/health ..."
  for i in $(seq 1 30); do
    if curl -fsS "http://127.0.0.1:${PORT}/api/v1/health" >/dev/null 2>&1; then
      return 0
    fi
    sleep 0.5
  done
  return 1
}

# ── In-place --update: replace ONLY the binary, preserve everything else ────
if [ "$MODE" = "update" ]; then
  [ -f "$BIN_PATH" ] || die "aetherdrive is not installed at ${BIN_PATH} — run a fresh install first."
  log "Stopping aetherdrive service (if running)..."
  systemctl stop aetherdrive.service 2>/dev/null || true
  log "Atomically replacing ${BIN_PATH} (data, .master.key, and ${ENV_FILE} preserved)..."
  NEW_BIN="${BIN_PATH}.new.$$"
  cp "$LOCAL_BIN" "$NEW_BIN"
  chmod 0755 "$NEW_BIN"
  mv -f "$NEW_BIN" "$BIN_PATH"
  cleanup_tmp
  log "Restarting aetherdrive service..."
  systemctl daemon-reload 2>/dev/null || true
  systemctl restart aetherdrive.service || systemctl start aetherdrive.service
  if ! wait_for_health; then
    warn "Service did not become healthy. Recent logs:"
    journalctl -u aetherdrive.service -n 30 --no-pager || true
    die "AetherDrive update failed to start"
  fi
  log "AetherDrive update complete and healthy at http://127.0.0.1:${PORT}/api/v1/health"
  exit 0
fi

# Dedicated unprivileged system user (no login shell).
if ! id "$SERVICE_USER" >/dev/null 2>&1; then
  if command -v useradd >/dev/null 2>&1; then
    useradd --system --home-dir "$DATA_ROOT" --shell /usr/sbin/nologin "$SERVICE_USER" 2>/dev/null || \
      useradd --system --home-dir "$DATA_ROOT" --shell /sbin/nologin "$SERVICE_USER" 2>/dev/null || \
      useradd --system --home-dir "$DATA_ROOT" --shell /bin/false "$SERVICE_USER"
  elif command -v adduser >/dev/null 2>&1; then
    adduser -S -D -h "$DATA_ROOT" -s /sbin/nologin "$SERVICE_USER"
  else
    die "cannot create system user (no useradd/adduser)"
  fi
  log "Created system user '$SERVICE_USER'"
fi

install -d -m 0750 -o "$SERVICE_USER" -g "$SERVICE_USER" "$DATA_ROOT"
install -d -m 0750 -o "$SERVICE_USER" -g "$SERVICE_USER" "$DATA_DIR"
install -d -m 0755 "$ENV_DIR"

log "Installing binary to $BIN_PATH"
install -m 0755 -o root -g root "$LOCAL_BIN" "$BIN_PATH"
cleanup_tmp

if [ ! -f "$ENV_FILE" ]; then
  log "Writing $ENV_FILE"
  cat > "$ENV_FILE" <<EOF
# AetherDrive runtime configuration
# Encryption at rest: the master key lives in ${DATA_DIR}/.master.key (0600)
# unless you set AETHER_MASTER_KEY (64-char hex) below. Back the key up
# separately from data/storage/ — losing it makes encrypted files unrecoverable.
DEV_MODE=false
HOST=0.0.0.0
PORT=${PORT}
DATA_DIR=${DATA_DIR}
MAX_WORKERS=1
CHUNK_SIZE_MB=8
# Adaptive HDD/SSD storage profile: auto | hdd | ssd
STORAGE_PROFILE=auto
EOF
  chmod 0640 "$ENV_FILE"
  chown root:"$SERVICE_USER" "$ENV_FILE"
else
  log "Keeping existing $ENV_FILE"
fi

log "Installing hardened systemd unit"
cat > "$UNIT_PATH" <<EOF
[Unit]
Description=AetherDrive — ultra-lightweight self-hosted cloud storage
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=${SERVICE_USER}
Group=${SERVICE_USER}
EnvironmentFile=${ENV_FILE}
ExecStart=${BIN_PATH}
WorkingDirectory=${DATA_ROOT}
Restart=on-failure
RestartSec=3
TimeoutStopSec=20
LimitNOFILE=65536
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ProtectKernelTunables=true
ProtectKernelModules=true
ProtectControlGroups=true
ReadWritePaths=${DATA_ROOT}
CapabilityBoundingSet=
AmbientCapabilities=
RestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX
LockPersonality=true

[Install]
WantedBy=multi-user.target
EOF
chmod 0644 "$UNIT_PATH"

systemctl daemon-reload
systemctl enable aetherdrive.service
systemctl restart aetherdrive.service

if ! wait_for_health; then
  warn "Service did not become healthy. Recent logs:"
  journalctl -u aetherdrive.service -n 30 --no-pager || true
  die "AetherDrive failed to start"
fi

SERVER_IP="$(hostname -I 2>/dev/null | awk '{print $1}')"
[ -n "$SERVER_IP" ] || SERVER_IP="$(ip -4 route get 1.1.1.1 2>/dev/null | awk '{for(i=1;i<=NF;i++) if($i=="src") print $(i+1); exit}')"
[ -n "$SERVER_IP" ] || SERVER_IP="<SERVER_IP>"

log "AetherDrive is running."
echo
echo "  Local URL : http://127.0.0.1:${PORT}"
echo "  LAN URL   : http://${SERVER_IP}:${PORT}"
echo
echo "  First-run setup: open the LAN URL in a browser and create the admin account."
echo "  Data dir: ${DATA_DIR}    Service: systemctl status aetherdrive"
echo "  Update: curl -fsSL https://raw.githubusercontent.com/ri-rafat/Aetherdrive/main/deploy/install.sh | sudo bash -s -- --update"
echo "  Uninstall: sudo bash install.sh --uninstall [--purge]"
