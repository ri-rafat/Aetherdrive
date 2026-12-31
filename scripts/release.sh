#!/usr/bin/env bash
# release.sh — build frontend, embed the SPA, cross-compile stripped static
# linux/amd64 + linux/arm64 release binaries, and write SHA256SUMS.txt.
# Usage (inside WSL): bash scripts/release.sh
set -euo pipefail
# Local WSL dev machines source the local toolchain env; a fresh public clone
# just uses whatever go/node are already on PATH from the repo root.
if [ -f /mnt/d/PlusWeb-Cloud/aetherdrive/scripts/wsl-env.sh ]; then
  # shellcheck disable=SC1091
  source /mnt/d/PlusWeb-Cloud/aetherdrive/scripts/wsl-env.sh
  cd "$PROJECT_ROOT"
else
  cd "$(dirname "$0")/.."
fi

VERSION="1.1.0"
OUT_DIR="dist-release"
BUILD_TIME="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
LDFLAGS="-s -w -X aetherdrive/web.BuildTime=${BUILD_TIME}"

echo "== release v${VERSION} · build_time=${BUILD_TIME} =="

echo "== frontend: npx tsc --noEmit && npm run build =="
(cd frontend && npx tsc --noEmit && npm run build)

echo "== embed frontend/dist into backend/web/dist =="
rm -rf backend/web/dist
cp -r frontend/dist backend/web/dist

echo "== cross-compile static CGO_ENABLED=0 linux binaries =="
rm -rf "$OUT_DIR"
mkdir -p "$OUT_DIR"
BINARIES=()
for ARCH in amd64 arm64; do
  NAME="aetherdrive-v${VERSION}-linux-${ARCH}"
  (
    cd backend
    CGO_ENABLED=0 GOOS=linux GOARCH="$ARCH" go build -trimpath \
      -ldflags "$LDFLAGS" -o "../${OUT_DIR}/${NAME}" ./cmd/server
  )
  BINARIES+=("$NAME")
done

echo "== write ${OUT_DIR}/SHA256SUMS.txt =="
(cd "$OUT_DIR" && sha256sum "${BINARIES[@]}" > SHA256SUMS.txt)

# Keep the local test binary in sync with the fresh stripped amd64 build.
mkdir -p bin
cp -f "${OUT_DIR}/aetherdrive-v${VERSION}-linux-amd64" bin/aetherdrive-server
chmod 755 bin/aetherdrive-server

echo "== artifacts in ${OUT_DIR}/ =="
ls -lh "$OUT_DIR"
echo "== ${OUT_DIR}/SHA256SUMS.txt =="
cat "${OUT_DIR}/SHA256SUMS.txt"
for NAME in "${BINARIES[@]}"; do
  SIZE="$(stat -c%s "${OUT_DIR}/${NAME}")"
  echo "binary: ${NAME}  size: ${SIZE} bytes  sha256: $(sha256sum "${OUT_DIR}/${NAME}" | cut -d' ' -f1)"
done
echo "== RELEASE BUILD OK (v${VERSION}) =="
