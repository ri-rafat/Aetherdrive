// Folders module: bulk idempotent tree creation for recursive uploads.
// The endpoint creates any missing folders in one WAL transaction so a
// 500-folder repository upload costs a single round-trip.
package folders

import (
	"database/sql"

	"aetherdrive/internal/pkg/store"
)

// Service is the folders module's business-logic core.
type Service struct {
	read     *sql.DB
	write    *sql.DB
	settings *store.Store
}

// NewService builds the folders service over the dual SQLite pools.
func NewService(read, write *sql.DB, settings *store.Store) *Service {
	return &Service{read: read, write: write, settings: settings}
}
