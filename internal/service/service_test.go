package service

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/example/url-short/internal/repository"
)

// fakeRepo implements repository.Repo for tests.
type fakeRepo struct {
	mu        sync.Mutex
	links     map[string]repository.Link
	createErr error
	// codeCollisions simulates N code-conflict errors on successive Create calls.
	codeCollisions      int
	aliasConflict       bool
	getByCodeOrAliasErr error
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{links: map[string]repository.Link{}}
}

func (f *fakeRepo) Create(link repository.Link) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.createErr != nil {
		return f.createErr
	}
	if f.codeCollisions > 0 {
		f.codeCollisions--
		return repository.ErrCodeConflict
	}
	if _, exists := f.links[link.Code]; exists {
		return repository.ErrCodeConflict
	}
	if link.Alias != "" {
		if f.aliasConflict {
			return repository.ErrAliasConflict
		}
		for _, l := range f.links {
			if l.Alias == link.Alias {
				return repository.ErrAliasConflict
			}
		}
	}
	if link.CreatedAt.IsZero() {
		link.CreatedAt = time.Now().UTC()
	}
	f.links[link.Code] = link
	return nil
}

func (f *fakeRepo) Get(code string) (repository.Link, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	l, ok := f.links[code]
	if !ok {
		return repository.Link{}, repository.ErrNotFound
	}
	return l, nil
}

func (f *fakeRepo) GetByCodeOrAlias(code string) (repository.Link, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.getByCodeOrAliasErr != nil {
		return repository.Link{}, f.getByCodeOrAliasErr
	}
	if l, ok := f.links[code]; ok {
		return l, nil
	}
	for _, l := range f.links {
		if l.Alias == code {
			return l, nil
		}
	}
	return repository.Link{}, repository.ErrNotFound
}

func (f *fakeRepo) IncrementClicks(code string) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	l, ok := f.links[code]
	if !ok {
		return 0, repository.ErrNotFound
	}
	l.Clicks++
	f.links[code] = l
	return l.Clicks, nil
}

func TestService_Create(t *testing.T) {
	t.Run("creates a link with generated code", func(t *testing.T) {
		repo := newFakeRepo()
		svc := New(repo)

		res, err := svc.Create(CreateInput{URL: "https://example.com/page"}, "http://localhost:8080")
		require.NoError(t, err)
		assert.Len(t, res.Code, 7)
		assert.Equal(t, "https://example.com/page", res.URL)
		assert.Equal(t, "http://localhost:8080/"+res.Code, res.ShortURL)
		assert.Equal(t, int64(0), res.Clicks)
		assert.NotEmpty(t, res.CreatedAt)
	})

	t.Run("creates a link with custom alias", func(t *testing.T) {
		repo := newFakeRepo()
		svc := New(repo)

		res, err := svc.Create(CreateInput{URL: "https://example.com", Alias: "my-link"}, "http://localhost:8080")
		require.NoError(t, err)
		assert.Equal(t, "my-link", res.Code)
		assert.Equal(t, "my-link", res.Alias)
		assert.Equal(t, "http://localhost:8080/my-link", res.ShortURL)
	})

	t.Run("retries on code collisions", func(t *testing.T) {
		repo := newFakeRepo()
		repo.codeCollisions = 3
		svc := New(repo)

		res, err := svc.Create(CreateInput{URL: "https://example.com"}, "http://localhost:8080")
		require.NoError(t, err)
		assert.Len(t, res.Code, 7)
	})

	t.Run("fails after exhausting code collision retries", func(t *testing.T) {
		repo := newFakeRepo()
		repo.codeCollisions = 100
		svc := New(repo)

		_, err := svc.Create(CreateInput{URL: "https://example.com"}, "http://localhost:8080")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "unique code")
	})

	t.Run("rejects invalid URL", func(t *testing.T) {
		repo := newFakeRepo()
		svc := New(repo)

		_, err := svc.Create(CreateInput{URL: "not-a-url"}, "http://localhost:8080")
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrInvalidInput)
	})

	t.Run("rejects invalid alias", func(t *testing.T) {
		repo := newFakeRepo()
		svc := New(repo)

		_, err := svc.Create(CreateInput{URL: "https://example.com", Alias: "no"}, "http://localhost:8080")
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrInvalidInput)
	})

	t.Run("maps alias conflict to ErrAliasConflict", func(t *testing.T) {
		repo := newFakeRepo()
		repo.aliasConflict = true
		svc := New(repo)

		_, err := svc.Create(CreateInput{URL: "https://example.com", Alias: "taken"}, "http://localhost:8080")
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrAliasConflict)
	})

	t.Run("propagates db error", func(t *testing.T) {
		repo := newFakeRepo()
		repo.createErr = errors.New("disk on fire")
		svc := New(repo)

		_, err := svc.Create(CreateInput{URL: "https://example.com"}, "http://localhost:8080")
		require.Error(t, err)
		assert.NotErrorIs(t, err, ErrInvalidInput)
		assert.Contains(t, err.Error(), "disk on fire")
	})
}

func TestService_Info(t *testing.T) {
	t.Run("returns link by code", func(t *testing.T) {
		repo := newFakeRepo()
		repo.links["abc1234"] = repository.Link{Code: "abc1234", URL: "https://example.com", Clicks: 3, CreatedAt: time.Now().UTC()}
		svc := New(repo)

		link, err := svc.Info("abc1234")
		require.NoError(t, err)
		assert.Equal(t, "abc1234", link.Code)
		assert.Equal(t, int64(3), link.Clicks)
	})

	t.Run("returns link by alias", func(t *testing.T) {
		repo := newFakeRepo()
		repo.links["xyz"] = repository.Link{Code: "xyz", Alias: "custom", URL: "https://example.com", CreatedAt: time.Now().UTC()}
		svc := New(repo)

		link, err := svc.Info("custom")
		require.NoError(t, err)
		assert.Equal(t, "xyz", link.Code)
	})

	t.Run("not found", func(t *testing.T) {
		repo := newFakeRepo()
		svc := New(repo)

		_, err := svc.Info("missing")
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrNotFound)
	})

	t.Run("empty code is invalid input", func(t *testing.T) {
		repo := newFakeRepo()
		svc := New(repo)

		_, err := svc.Info("   ")
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrInvalidInput)
	})

	t.Run("db error propagates", func(t *testing.T) {
		repo := newFakeRepo()
		repo.getByCodeOrAliasErr = errors.New("db down")
		svc := New(repo)

		_, err := svc.Info("abc")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "db down")
	})
}

func TestService_Redirect(t *testing.T) {
	t.Run("returns link and increments clicks", func(t *testing.T) {
		repo := newFakeRepo()
		repo.links["abc1234"] = repository.Link{Code: "abc1234", URL: "https://example.com", Clicks: 1, CreatedAt: time.Now().UTC()}
		svc := New(repo)

		link, err := svc.Redirect("abc1234")
		require.NoError(t, err)
		assert.Equal(t, "https://example.com", link.URL)
		assert.Equal(t, int64(2), link.Clicks)

		stored, err := repo.Get("abc1234")
		require.NoError(t, err)
		assert.Equal(t, int64(2), stored.Clicks)
	})

	t.Run("not found", func(t *testing.T) {
		repo := newFakeRepo()
		svc := New(repo)

		_, err := svc.Redirect("missing")
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrNotFound)
	})
}
