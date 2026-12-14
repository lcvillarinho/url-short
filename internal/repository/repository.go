// Package repository defines the persistence layer for links.
package repository

import (
	"errors"
	"time"
)

// Link is a stored shortened URL.
type Link struct {
	Code      string
	Alias     string // empty if none
	URL       string
	Clicks    int64
	CreatedAt time.Time
}

var (
	// ErrNotFound is returned when a link does not exist.
	ErrNotFound = errors.New("repository: link not found")
	// ErrCodeConflict is returned when a generated code collides with an existing one.
	ErrCodeConflict = errors.New("repository: code already in use")
	// ErrAliasConflict is returned when a custom alias is already in use.
	ErrAliasConflict = errors.New("repository: alias already in use")
)

// Repo is the persistence interface used by the service layer.
type Repo interface {
	// Create inserts a new link. Code must already be set; alias may be empty.
	Create(link Link) error
	// Get returns a link by code. Returns ErrNotFound if missing.
	Get(code string) (Link, error)
	// GetByCodeOrAlias returns a link by code or custom alias.
	GetByCodeOrAlias(code string) (Link, error)
	// IncrementClicks atomically increments the click counter and returns the new value.
	IncrementClicks(code string) (int64, error)
}
