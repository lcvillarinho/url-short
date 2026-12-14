package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// Migration is idempotent.
const migration = `
CREATE TABLE IF NOT EXISTS links (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    code TEXT NOT NULL UNIQUE,
    alias TEXT UNIQUE,
    url TEXT NOT NULL,
    clicks INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_links_code ON links(code);
`

// SQLite is a database/sql-backed Repo.
type SQLite struct {
	db *sql.DB
}

// Open opens (creating if needed) the SQLite database at path, applies the
// migration, and configures WAL and busy_timeout.
func Open(path string) (*SQLite, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("repository: open: %w", err)
	}
	// SQLite is single-writer; keep a single connection to avoid
	// SQLITE_BUSY under concurrency.
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(migration); err != nil {
		db.Close()
		return nil, fmt.Errorf("repository: migration: %w", err)
	}
	return &SQLite{db: db}, nil
}

// Close closes the underlying database.
func (s *SQLite) Close() error {
	return s.db.Close()
}

func (s *SQLite) Create(link Link) error {
	if link.CreatedAt.IsZero() {
		link.CreatedAt = time.Now().UTC()
	}
	_, err := s.db.Exec(
		`INSERT INTO links (code, alias, url, clicks, created_at) VALUES (?, NULLIF(?, ''), ?, 0, ?)`,
		link.Code, link.Alias, link.URL, link.CreatedAt.Format(time.RFC3339Nano),
	)
	if err != nil {
		if isUniqueViolation(err, "alias") {
			return ErrAliasConflict
		}
		if isUniqueViolation(err, "code") {
			return ErrCodeConflict
		}
		return fmt.Errorf("repository: create: %w", err)
	}
	return nil
}

func (s *SQLite) Get(code string) (Link, error) {
	return s.get(`SELECT code, COALESCE(alias, ''), url, clicks, created_at FROM links WHERE code = ?`, code)
}

func (s *SQLite) GetByCodeOrAlias(code string) (Link, error) {
	return s.get(`SELECT code, COALESCE(alias, ''), url, clicks, created_at FROM links WHERE code = ? OR alias = ?`, code, code)
}

func (s *SQLite) get(query string, args ...any) (Link, error) {
	var (
		link    Link
		created string
	)
	err := s.db.QueryRow(query, args...).Scan(&link.Code, &link.Alias, &link.URL, &link.Clicks, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return Link{}, ErrNotFound
	}
	if err != nil {
		return Link{}, fmt.Errorf("repository: get: %w", err)
	}
	t, err := time.Parse(time.RFC3339Nano, created)
	if err != nil {
		return Link{}, fmt.Errorf("repository: parse created_at: %w", err)
	}
	link.CreatedAt = t
	return link, nil
}

func (s *SQLite) IncrementClicks(code string) (int64, error) {
	res, err := s.db.Exec(`UPDATE links SET clicks = clicks + 1 WHERE code = ? OR alias = ?`, code, code)
	if err != nil {
		return 0, fmt.Errorf("repository: increment clicks: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("repository: increment clicks: %w", err)
	}
	if n == 0 {
		return 0, ErrNotFound
	}
	var clicks int64
	err = s.db.QueryRow(`SELECT clicks FROM links WHERE code = ? OR alias = ?`, code, code).Scan(&clicks)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrNotFound
		}
		return 0, fmt.Errorf("repository: read clicks: %w", err)
	}
	return clicks, nil
}

func isUniqueViolation(err error, column string) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique") && strings.Contains(msg, column)
}
