// Self-healing SQLite driver wrapper (Phase 8C-2). A long-running server on
// a WAL database (especially on a shared/DrvFs mount) can have a pooled
// connection land in SQLITE_PROTOCOL ("locking protocol") / BUSY after the
// WAL shared-memory index changes underneath it. That connection then fails
// every query in microseconds until the process restarts — this was the live
// login "internal server error" root cause. Mapping those transient errors
// to driver.ErrBadConn makes database/sql discard the poisoned connection
// and transparently dial a fresh one on the same request. No CGO.
package db

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"sync"

	"modernc.org/sqlite"
)

const healDriverName = "aether-sqlite"

var registerHealOnce sync.Once

func registerHealDriver() {
	registerHealOnce.Do(func() {
		sql.Register(healDriverName, &healDriver{inner: &sqlite.Driver{}})
	})
}

// isTransientConnError reports whether err means the connection itself is in
// a bad WAL/lock state rather than the statement being invalid.
func isTransientConnError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, driver.ErrBadConn) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "locking protocol") ||
		strings.Contains(msg, "database is locked") ||
		strings.Contains(msg, "database table is locked") ||
		strings.Contains(msg, "disk i/o error") ||
		strings.Contains(msg, "bad connection") ||
		strings.Contains(msg, "connection is busy")
}

func mapConnErr(err error, inTx bool) error {
	if err != nil && !inTx && isTransientConnError(err) {
		return driver.ErrBadConn
	}
	return err
}

type healDriver struct{ inner driver.Driver }

func (d *healDriver) Open(name string) (driver.Conn, error) {
	c, err := d.inner.Open(name)
	if err != nil {
		return nil, mapConnErr(err, false)
	}
	return &healConn{Conn: c}, nil
}

// healConn wraps one modernc connection and translates poisoned-connection
// errors into driver.ErrBadConn so database/sql retries on a fresh dial.
type healConn struct {
	driver.Conn
	inTx bool
}

func (c *healConn) Prepare(query string) (driver.Stmt, error) {
	st, err := c.Conn.Prepare(query)
	return st, mapConnErr(err, c.inTx)
}

func (c *healConn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	if p, ok := c.Conn.(driver.ConnPrepareContext); ok {
		st, err := p.PrepareContext(ctx, query)
		return st, mapConnErr(err, c.inTx)
	}
	return c.Prepare(query)
}

func (c *healConn) Close() error { return c.Conn.Close() }

func (c *healConn) Begin() (driver.Tx, error) {
	tx, err := c.Conn.Begin()
	if err != nil {
		return nil, mapConnErr(err, false)
	}
	c.inTx = true
	return &healTx{inner: tx, c: c}, nil
}

func (c *healConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if bt, ok := c.Conn.(driver.ConnBeginTx); ok {
		tx, err := bt.BeginTx(ctx, opts)
		if err != nil {
			return nil, mapConnErr(err, false)
		}
		c.inTx = true
		return &healTx{inner: tx, c: c}, nil
	}
	return c.Begin()
}

func (c *healConn) ExecContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Result, error) {
	ex, ok := c.Conn.(driver.ExecerContext)
	if !ok {
		return nil, driver.ErrSkip
	}
	res, err := ex.ExecContext(ctx, q, args)
	if err != nil {
		return nil, mapConnErr(err, c.inTx)
	}
	return res, nil
}

func (c *healConn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	qr, ok := c.Conn.(driver.QueryerContext)
	if !ok {
		return nil, driver.ErrSkip
	}
	rows, err := qr.QueryContext(ctx, q, args)
	if err != nil {
		return nil, mapConnErr(err, c.inTx)
	}
	return rows, nil
}

func (c *healConn) Ping(ctx context.Context) error {
	if p, ok := c.Conn.(driver.Pinger); ok {
		return mapConnErr(p.Ping(ctx), c.inTx)
	}
	return nil
}

func (c *healConn) ResetSession(ctx context.Context) error {
	if r, ok := c.Conn.(driver.SessionResetter); ok {
		return mapConnErr(r.ResetSession(ctx), c.inTx)
	}
	return nil
}

type healTx struct {
	inner driver.Tx
	c     *healConn
}

func (t *healTx) Commit() error {
	t.c.inTx = false
	return mapConnErr(t.inner.Commit(), false)
}

func (t *healTx) Rollback() error {
	t.c.inTx = false
	return t.inner.Rollback()
}
