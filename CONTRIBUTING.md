# Contributing to AetherDrive

Welcome — contributions of code, bug reports, documentation, and test ideas are
appreciated. AetherDrive is a single static Go binary with an embedded React
SPA, built for low-resource servers.

Maintainer: **Rafat · Plusweb solution ltd** (`rafatk302@gmail.com`).

## Local development

Prerequisites: Go 1.22+, Node 20+, and (for the race detector / SQLite driver)
a C toolchain when running `CGO_ENABLED=1 go test -race ./...`.

```bash
# Frontend — typecheck + production build (embeds into backend/web/dist)
cd frontend && npm install && npx tsc --noEmit && npm run build
cd ..
rm -rf backend/web/dist && cp -r frontend/dist backend/web/dist

# Backend — build the single binary
cd backend && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath \
  -ldflags "-X aetherdrive/web.BuildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  -o ../bin/aetherdrive-server ./cmd/server
cd ..

# Run locally (dev admin bootstrap is on by default — never in production)
HOST=0.0.0.0 PORT=8080 DEV_MODE=true ./bin/aetherdrive-server
# → http://localhost:8080
```

On Linux you can also use the bundled helpers:

```bash
bash scripts/release.sh          # frontend + embed + linux/amd64 & linux/arm64 binaries + SHA256SUMS.txt
```

## Pull-request standards

- Keep every source file **≤ 300 lines** (`FILES_OVER_300: NONE`).
- Frontend must pass `npx tsc --noEmit && npm run build`.
- Backend must pass `go vet ./...` and `CGO_ENABLED=1 go test -race ./...`.
- Never commit secrets or runtime data: `.master.key`, `*.db*`, `.env`,
  `data/`, `bin/`, or build output — all are covered by `.gitignore`.
- Prefer small, focused PRs with a clear description of the change and how you
  verified it. Add tests alongside behavior changes where practical.
- By contributing you agree your work is licensed under the MIT License.
