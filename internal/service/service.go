// Package service contains business logic for URL shortening.
package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/example/url-short/internal/code"
	"github.com/example/url-short/internal/repository"
	"github.com/example/url-short/internal/validate"
)

// ErrInvalidInput indicates a bad request (validation failure, malformed input).
var ErrInvalidInput = errors.New("service: invalid input")

// InvalidInputError is returned for validation failures; it carries a
// user-facing message.
type InvalidInputError struct{ Message string }

func (e *InvalidInputError) Error() string        { return e.Message }
func (e *InvalidInputError) Is(target error) bool { return target == ErrInvalidInput }

func invalid(err error) error {
	if err == nil {
		return nil
	}
	return &InvalidInputError{Message: err.Error()}
}

// ErrAliasConflict indicates a custom alias was already taken.
var ErrAliasConflict = repository.ErrAliasConflict

// ErrNotFound indicates the link does not exist.
var ErrNotFound = repository.ErrNotFound

const maxCodeAttempts = 5

// Service orchestrates validation, code generation and persistence.
type Service struct {
	repo repository.Repo
	// codeLength is overridable for tests.
	codeLength int
	// maxAttempts is overridable for tests.
	maxAttempts int
}

// New creates a Service with the given repository.
func New(repo repository.Repo) *Service {
	return &Service{repo: repo, codeLength: code.DefaultLength, maxAttempts: maxCodeAttempts}
}

// CreateInput is the input for Create.
type CreateInput struct {
	URL   string
	Alias string
}

// CreateResult is the output of Create.
type CreateResult struct {
	Code      string
	Alias     string
	URL       string
	Clicks    int64
	CreatedAt string // RFC3339
	ShortURL  string
}

// Create validates input, generates a code (or uses the alias as the code)
// and persists the link.
func (s *Service) Create(in CreateInput, baseURL string) (CreateResult, error) {
	if err := validate.URL(in.URL); err != nil {
		return CreateResult{}, invalid(err)
	}
	alias := strings.TrimSpace(in.Alias)
	if alias != "" {
		if err := validate.Alias(alias); err != nil {
			return CreateResult{}, invalid(err)
		}
	}
	baseURL = strings.TrimRight(baseURL, "/")

	if alias != "" {
		// Custom alias used as the code itself.
		link := repository.Link{Code: alias, Alias: alias, URL: in.URL}
		if err := s.repo.Create(link); err != nil {
			if errors.Is(err, repository.ErrAliasConflict) || errors.Is(err, repository.ErrCodeConflict) {
				return CreateResult{}, ErrAliasConflict
			}
			return CreateResult{}, fmt.Errorf("service: create: %w", err)
		}
		created, err := s.repo.Get(alias)
		if err != nil {
			return CreateResult{}, fmt.Errorf("service: fetch created: %w", err)
		}
		return buildResult(created, baseURL), nil
	}

	var lastErr error
	for attempt := 0; attempt < s.maxAttempts; attempt++ {
		gen, err := code.Generate(s.codeLength)
		if err != nil {
			return CreateResult{}, fmt.Errorf("service: generate code: %w", err)
		}
		link := repository.Link{Code: gen, URL: in.URL}
		if err := s.repo.Create(link); err != nil {
			if errors.Is(err, repository.ErrCodeConflict) {
				lastErr = err
				continue
			}
			return CreateResult{}, fmt.Errorf("service: create: %w", err)
		}
		created, err := s.repo.Get(gen)
		if err != nil {
			return CreateResult{}, fmt.Errorf("service: fetch created: %w", err)
		}
		return buildResult(created, baseURL), nil
	}
	return CreateResult{}, fmt.Errorf("service: could not allocate unique code: %w", lastErr)
}

// Info returns link metadata by code or alias.
func (s *Service) Info(codeOrAlias string) (repository.Link, error) {
	if strings.TrimSpace(codeOrAlias) == "" {
		return repository.Link{}, invalid(errors.New("code must not be empty"))
	}
	link, err := s.repo.GetByCodeOrAlias(codeOrAlias)
	if err != nil {
		return repository.Link{}, err
	}
	return link, nil
}

// Redirect resolves codeOrAlias and increments clicks atomically.
func (s *Service) Redirect(codeOrAlias string) (repository.Link, error) {
	link, err := s.repo.GetByCodeOrAlias(codeOrAlias)
	if err != nil {
		return repository.Link{}, err
	}
	if _, err := s.repo.IncrementClicks(link.Code); err != nil {
		return repository.Link{}, err
	}
	link.Clicks++
	return link, nil
}

func buildResult(link repository.Link, baseURL string) CreateResult {
	return CreateResult{
		Code:      link.Code,
		Alias:     link.Alias,
		URL:       link.URL,
		Clicks:    link.Clicks,
		CreatedAt: link.CreatedAt.Format(time.RFC3339),
		ShortURL:  baseURL + "/" + link.Code,
	}
}
