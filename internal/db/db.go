// Package db owns the SQLite file of the Instance: the data-dir startup
// sequence, the exclusive lock, the embedded goose migrations and the sqlc
// queries in internal/db/store (A-6).
package db

import (
	"database/sql"
	"errors"
	"os"
	"sync"

	_ "modernc.org/sqlite" // registers the "sqlite" driver of A-6
)

// FileName is the database file inside the data directory (A-5).
const FileName = "microjira.db"

// errLockHeld reports that another open file description holds the data-dir
// lock. lockFile returns it wrapped by no other error, and callers map it to
// ErrLocked.
var errLockHeld = errors.New("lock held")

// DSN builds the A-6 connection string for path: WAL, foreign keys, a 5 s busy
// timeout, NORMAL synchronous and immediate write transactions. It has no
// "file:" prefix, so a Windows path with backslashes survives; busy_timeout
// comes first so the WAL switch waits for a busy file.
func DSN(path string) string {
	return path + "?_pragma=busy_timeout(5000)" +
		"&_pragma=journal_mode(WAL)" +
		"&_pragma=foreign_keys(1)" +
		"&_pragma=synchronous(NORMAL)" +
		"&_txlock=immediate"
}

// Open opens the SQLite file at path without taking the data-dir lock and
// without migrating: `backup` (027) and tests use it. A missing path is created
// as an empty database; the caller checks existence itself.
func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", DSN(path))
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(4)

	if err := db.Ping(); err != nil {
		_ = db.Close()

		return nil, err
	}

	return db, nil
}

// Handle is one started data directory: the open database and the held
// `.lock`. Close releases both exactly once.
type Handle struct {
	DB *sql.DB

	lock      *os.File
	closeOnce sync.Once
	closeErr  error
}

// Close closes the database, then unlocks and closes the lock file. The first
// call runs the sequence; every later call returns the same result. It is valid
// only for a Handle that OpenDataDir returned: a zero Handle has no lock file.
func (h *Handle) Close() error {
	h.closeOnce.Do(func() {
		var errs []error

		if h.DB != nil {
			if err := h.DB.Close(); err != nil {
				errs = append(errs, err)
			}
		}

		if err := unlockFile(h.lock); err != nil {
			errs = append(errs, err)
		}
		if err := h.lock.Close(); err != nil {
			errs = append(errs, err)
		}

		h.closeErr = errors.Join(errs...)
	})

	return h.closeErr
}
