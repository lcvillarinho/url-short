package repository

import (
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func openTest(t *testing.T) (*SQLite, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	repo, err := Open(path)
	require.NoError(t, err)
	t.Cleanup(func() { repo.Close() })
	return repo, path
}

func TestSQLite_CreateAndGet(t *testing.T) {
	t.Run("round-trip", func(t *testing.T) {
		repo, _ := openTest(t)
		link := Link{Code: "abc1234", URL: "https://example.com", CreatedAt: time.Now().UTC()}
		require.NoError(t, repo.Create(link))

		got, err := repo.Get("abc1234")
		require.NoError(t, err)
		assert.Equal(t, "abc1234", got.Code)
		assert.Equal(t, "https://example.com", got.URL)
		assert.Equal(t, int64(0), got.Clicks)
		assert.False(t, got.CreatedAt.IsZero())
	})

	t.Run("create with alias", func(t *testing.T) {
		repo, _ := openTest(t)
		require.NoError(t, repo.Create(Link{Code: "custom", Alias: "custom", URL: "https://example.com"}))

		got, err := repo.Get("custom")
		require.NoError(t, err)
		assert.Equal(t, "custom", got.Alias)
	})

	t.Run("get missing returns ErrNotFound", func(t *testing.T) {
		repo, _ := openTest(t)
		_, err := repo.Get("nope")
		require.ErrorIs(t, err, ErrNotFound)
	})
}

func TestSQLite_UniqueConstraints(t *testing.T) {
	t.Run("duplicate code returns ErrCodeConflict", func(t *testing.T) {
		repo, _ := openTest(t)
		require.NoError(t, repo.Create(Link{Code: "dup", URL: "https://a.com"}))
		err := repo.Create(Link{Code: "dup", URL: "https://b.com"})
		require.ErrorIs(t, err, ErrCodeConflict)
	})

	t.Run("duplicate alias returns ErrAliasConflict", func(t *testing.T) {
		repo, _ := openTest(t)
		require.NoError(t, repo.Create(Link{Code: "firstcode1", Alias: "taken", URL: "https://a.com"}))
		err := repo.Create(Link{Code: "secondcode2", Alias: "taken", URL: "https://b.com"})
		require.ErrorIs(t, err, ErrAliasConflict)
	})
}

func TestSQLite_IncrementClicks(t *testing.T) {
	t.Run("increments and persists", func(t *testing.T) {
		repo, _ := openTest(t)
		require.NoError(t, repo.Create(Link{Code: "inc", URL: "https://example.com"}))

		v1, err := repo.IncrementClicks("inc")
		require.NoError(t, err)
		assert.Equal(t, int64(1), v1)

		v2, err := repo.IncrementClicks("inc")
		require.NoError(t, err)
		assert.Equal(t, int64(2), v2)

		got, err := repo.Get("inc")
		require.NoError(t, err)
		assert.Equal(t, int64(2), got.Clicks)
	})

	t.Run("missing code returns ErrNotFound", func(t *testing.T) {
		repo, _ := openTest(t)
		_, err := repo.IncrementClicks("missing")
		require.ErrorIs(t, err, ErrNotFound)
	})
}

func TestSQLite_GetByCodeOrAlias(t *testing.T) {
	t.Run("finds by code and by alias", func(t *testing.T) {
		repo, _ := openTest(t)
		require.NoError(t, repo.Create(Link{Code: "generated1", Alias: "custom", URL: "https://example.com"}))

		byCode, err := repo.GetByCodeOrAlias("generated1")
		require.NoError(t, err)
		assert.Equal(t, "generated1", byCode.Code)

		byAlias, err := repo.GetByCodeOrAlias("custom")
		require.NoError(t, err)
		assert.Equal(t, "generated1", byAlias.Code)
	})
}

func TestSQLite_MigrationIdempotent(t *testing.T) {
	t.Run("opening twice against the same file works", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "test.db")
		repo1, err := Open(path)
		require.NoError(t, err)
		require.NoError(t, repo1.Create(Link{Code: "keep", URL: "https://example.com"}))
		require.NoError(t, repo1.Close())

		repo2, err := Open(path)
		require.NoError(t, err)
		defer repo2.Close()
		got, err := repo2.Get("keep")
		require.NoError(t, err)
		assert.Equal(t, "https://example.com", got.URL)
	})
}

func TestSQLite_ConcurrentIncrement(t *testing.T) {
	t.Run("concurrent increments land exactly", func(t *testing.T) {
		repo, _ := openTest(t)
		require.NoError(t, repo.Create(Link{Code: "race", URL: "https://example.com"}))

		const workers = 50
		var wg sync.WaitGroup
		errs := make(chan error, workers)
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if _, err := repo.IncrementClicks("race"); err != nil {
					errs <- err
				}
			}()
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			t.Errorf("increment error: %v", err)
		}

		got, err := repo.Get("race")
		require.NoError(t, err)
		assert.Equal(t, int64(workers), got.Clicks)
	})
}
