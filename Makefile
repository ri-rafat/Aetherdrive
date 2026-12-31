# AetherDrive — single-binary build & workflow
# Usage: make dev-backend | dev-frontend | build | test-regular | backup
#
# Verification environment (00_AI_RULES.md): build + tests run inside WSL
# against a CGO_ENABLED=0 linux/amd64 binary. Windows Smart App Control is
# never triggered because nothing is executed on the Windows side.

.PHONY: dev-backend dev-frontend build test-regular backup clean

BIN     := bin/aetherdrive-server
# Explicit cross-compile target: one static linux/amd64 binary from anywhere.
GOBUILD := CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath

# Run the Go backend in watch-less dev mode (SPA proxied by Vite in dev-frontend).
dev-backend:
	cd backend && go run ./cmd/server

# Run the Vite dev server with /api proxied to :8080.
dev-frontend:
	cd frontend && npm run dev

# Full build: compile frontend, copy dist into backend/web, embed into one binary.
build:
	cd frontend && npm run build
	rm -rf backend/web/dist
	cp -r frontend/dist backend/web/dist
	cd backend && $(GOBUILD) -o ../$(BIN) ./cmd/server
	@echo "built $(BIN) ($$(du -h $(BIN) | cut -f1))"

# Backend verification (vet + race-tested unit tests).
test-regular: build
	cd backend && go vet ./... && CGO_ENABLED=1 go test -race ./...

# Lightweight SQLite online snapshot (7-day retention, never touches storage/).
backup:
	bash backup/scripts/snapshot_db.sh

clean:
	rm -rf bin backend/web/dist frontend/dist
