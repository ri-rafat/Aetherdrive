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

## Release & QA Workflow (local-first — never auto-push)

1. **Local build & automated tests** — `go vet` + `go test -race ./...`,
   `tsc --noEmit` + `npm run build`, file-size check, and the full regular
   suite (`bash scripts/wsl-test-regular.sh`) must all pass locally.
2. **Visual QA on the local server** — deploy only to the local WSL server
   (`http://172.16.10.2:8080`) and inspect the change in the browser.
3. **Explicit maintainer sign-off** — no `git push`, no `git tag`, and no
   GitHub write-API calls until the maintainer has personally inspected the
   local build and approved the release.
4. **Version bump & tag push** — only after sign-off: bump `vX.Y.Z`, then
   push the commit and tag.
5. **Automated stable release** — GitHub Actions publishes the stable
   release from the pushed tag.

Commit attribution: set your email **repo-locally** (never `--global`) to
the address linked to your GitHub account, e.g.
`git config --local user.email "<your-github-email>"`, so commits attribute
cleanly to the right GitHub user.

## Pull-request standards

- Keep every source file **≤ 300 lines** (`FILES_OVER_300: NONE`).
- Frontend must pass `npx tsc --noEmit && npm run build`.
- Backend must pass `go vet ./...` and `CGO_ENABLED=1 go test -race ./...`.
- Never commit secrets or runtime data: `.master.key`, `*.db*`, `.env`,
  `data/`, `bin/`, or build output — all are covered by `.gitignore`.
- Prefer small, focused PRs with a clear description of the change and how you
  verified it. Add tests alongside behavior changes where practical.
- By contributing you agree your work is licensed under the MIT License.
