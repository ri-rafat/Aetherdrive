// Uploads repository — SQL only for the upload_sessions table. The
// received-chunks bookkeeping is a read-modify-write executed inside a
// transaction on the single-writer pool, so 3 parallel chunk PUTs per file
// can never lose an index update.
package uploads

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
)

// Repo executes upload SQL over the dual pools.
type Repo struct {
	Read  *sql.DB
	Write *sql.DB
}

// NewRepo creates the uploads repository.
func NewRepo(read, write *sql.DB) *Repo { return &Repo{Read: read, Write: write} }

// Session is one resumable-upload row.
type Session struct {
	ID             string
	UserID         string
	ParentID       *string
	Filename       string
	TotalSize      int64
	ChunkSize      int64
	ReceivedChunks []int
	TempPath       string
	ExpiresAt      string
	CreatedAt      string
	// Phase 4C envelope encryption state for the in-flight .part file.
	EncAlg         string
	EncKeyWrapped  string
	EncNoncePrefix string
	EncAAD         string
}

const sessionCols = `id, user_id, COALESCE(parent_id,''), filename, total_size,
	chunk_size, received_chunks, temp_path, expires_at, created_at,
	enc_alg, enc_key_wrapped, enc_nonce_prefix, enc_aad`

func scanSession(scan func(dest ...interface{}) error) (*Session, error) {
	var (
		s            Session
		parent       string
		receivedJSON string
	)
	err := scan(&s.ID, &s.UserID, &parent, &s.Filename, &s.TotalSize,
		&s.ChunkSize, &receivedJSON, &s.TempPath, &s.ExpiresAt, &s.CreatedAt,
		&s.EncAlg, &s.EncKeyWrapped, &s.EncNoncePrefix, &s.EncAAD)
	if err != nil {
		return nil, err
	}
	if parent != "" {
		s.ParentID = &parent
	}
	_ = json.Unmarshal([]byte(receivedJSON), &s.ReceivedChunks)
	if s.ReceivedChunks == nil {
		s.ReceivedChunks = []int{}
	}
	return &s, nil
}

// Insert creates the session row.
func (r *Repo) Insert(ctx context.Context, s *Session) error {
	received, err := json.Marshal(s.ReceivedChunks)
	if err != nil {
		return err
	}
	_, err = r.Write.ExecContext(ctx, `
		INSERT INTO upload_sessions
			(id, user_id, parent_id, filename, total_size, chunk_size,
			 received_chunks, temp_path, expires_at, created_at,
			 enc_alg, enc_key_wrapped, enc_nonce_prefix, enc_aad)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		s.ID, s.UserID, s.ParentID, s.Filename, s.TotalSize, s.ChunkSize,
		string(received), s.TempPath, s.ExpiresAt, s.CreatedAt,
		s.EncAlg, s.EncKeyWrapped, s.EncNoncePrefix, s.EncAAD)
	return err
}

// Get loads one session scoped to its owner (nil when missing).
func (r *Repo) Get(ctx context.Context, userID, id string) (*Session, error) {
	q := "SELECT " + sessionCols + " FROM upload_sessions WHERE id = ? AND user_id = ?"
	s, err := scanSession(func(dest ...interface{}) error {
		return r.Read.QueryRowContext(ctx, q, id, userID).Scan(dest...)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return s, err
}

// MarkChunkReceived adds one index to the session's received set inside a
// transaction (single-writer pool ⇒ serialized read-modify-write).
func (r *Repo) MarkChunkReceived(ctx context.Context, userID, id string, index int) error {
	tx, err := r.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	var raw string
	err = tx.QueryRowContext(ctx,
		"SELECT received_chunks FROM upload_sessions WHERE id = ? AND user_id = ?",
		id, userID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if err != nil {
		return err
	}
	var list []int
	_ = json.Unmarshal([]byte(raw), &list)
	for _, v := range list {
		if v == index {
			return tx.Commit() // idempotent retry — already recorded
		}
	}
	list = append(list, index)
	updated, merr := json.Marshal(list)
	if merr != nil {
		return merr
	}
	if _, err := tx.ExecContext(ctx,
		"UPDATE upload_sessions SET received_chunks = ? WHERE id = ? AND user_id = ?",
		string(updated), id, userID); err != nil {
		return err
	}
	return tx.Commit()
}

// Delete removes the session row (owner-scoped).
func (r *Repo) Delete(ctx context.Context, userID, id string) error {
	_, err := r.Write.ExecContext(ctx,
		"DELETE FROM upload_sessions WHERE id = ? AND user_id = ?", id, userID)
	return err
}

// ListExpired returns ids of sessions that expired before `before`
// (RFC3339) — fuel for the cleanup reaper.
func (r *Repo) ListExpired(ctx context.Context, before string) ([]Session, error) {
	q := "SELECT " + sessionCols + " FROM upload_sessions WHERE expires_at <= ?"
	rows, err := r.Read.QueryContext(ctx, q, before)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Session, 0, 4)
	for rows.Next() {
		s, err := scanSession(func(dest ...interface{}) error { return rows.Scan(dest...) })
		if err != nil {
			return nil, err
		}
		out = append(out, *s)
	}
	return out, rows.Err()
}

// CountActive counts a user's unexpired upload sessions (now = RFC3339).
func (r *Repo) CountActive(ctx context.Context, userID, now string) (int, error) {
	var n int
	err := r.Read.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM upload_sessions WHERE user_id = ? AND expires_at > ?",
		userID, now).Scan(&n)
	return n, err
}
