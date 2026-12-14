package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/example/url-short/internal/repository"
	"github.com/example/url-short/internal/service"
)

// stubRepo satisfies repository.Repo with predictable behavior.
type stubRepo struct {
	createErr func(link repository.Link) error
	getFn     func(code string) (repository.Link, error)
	incFn     func(code string) (int64, error)
	getByAny  func(s string) (repository.Link, error)
}

func (s *stubRepo) Get(code string) (repository.Link, error) { return s.getFn(code) }
func (s *stubRepo) GetByCodeOrAlias(code string) (repository.Link, error) {
	return s.getByAny(code)
}
func (s *stubRepo) IncrementClicks(code string) (int64, error) { return s.incFn(code) }
func (s *stubRepo) Create(link repository.Link) error {
	if s.createErr != nil {
		return s.createErr(link)
	}
	return nil
}

// stubService builds a service with a stubbed repo. Note svc is created via
// service.New so it exercises the real business logic.
func newTestHandler(t *testing.T, stub *stubRepo) (*Handler, *echo.Echo) {
	t.Helper()
	svc := service.New(stub)
	h := New(svc, "http://localhost:8080")
	e := echo.New()
	e.POST("/api/links", h.CreateLink)
	e.GET("/api/links/:code", h.GetLink)
	e.GET("/:code", h.Redirect)
	return h, e
}

func decodeJSON(t *testing.T, body []byte, into any) {
	t.Helper()
	require.NoError(t, json.Unmarshal(body, into))
}

func TestHandler_CreateLink(t *testing.T) {
	t.Run("success with generated code", func(t *testing.T) {
		var stored repository.Link
		var generated string
		stub := &stubRepo{
			createErr: func(link repository.Link) error {
				stored = link
				generated = link.Code
				return nil
			},
			getFn: func(code string) (repository.Link, error) {
				if code != generated {
					return repository.Link{}, repository.ErrNotFound
				}
				return repository.Link{Code: code, URL: stored.URL, Clicks: 0, CreatedAt: time.Now().UTC()}, nil
			},
			getByAny: func(s string) (repository.Link, error) {
				if s == generated {
					return repository.Link{Code: generated, URL: stored.URL, Clicks: 0, CreatedAt: time.Now().UTC()}, nil
				}
				return repository.Link{}, repository.ErrNotFound
			},
			incFn: func(code string) (int64, error) { return 1, nil },
		}
		_, e := newTestHandler(t, stub)

		req := httptest.NewRequest(http.MethodPost, "/api/links", strings.NewReader(`{"url":"https://example.com/foo"}`))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusCreated, rec.Code)
		var body map[string]any
		decodeJSON(t, rec.Body.Bytes(), &body)
		assert.Equal(t, generated, body["code"])
		assert.Equal(t, "https://example.com/foo", body["url"])
		assert.Equal(t, "http://localhost:8080/"+generated, body["short_url"])
		assert.Equal(t, float64(0), body["clicks"])
		assert.Contains(t, body, "created_at")
	})

	t.Run("malformed JSON returns 400", func(t *testing.T) {
		stub := &stubRepo{
			createErr: func(link repository.Link) error { return nil },
			getFn:     func(code string) (repository.Link, error) { return repository.Link{}, repository.ErrNotFound },
			getByAny:  func(s string) (repository.Link, error) { return repository.Link{}, repository.ErrNotFound },
			incFn:     func(code string) (int64, error) { return 1, nil },
		}
		_, e := newTestHandler(t, stub)

		req := httptest.NewRequest(http.MethodPost, "/api/links", strings.NewReader(`{not json`))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
		var body map[string]any
		decodeJSON(t, rec.Body.Bytes(), &body)
		assert.Contains(t, body["error"], "malformed")
	})

	t.Run("invalid URL returns 400", func(t *testing.T) {
		stub := &stubRepo{
			createErr: func(link repository.Link) error { return nil },
			getFn:     func(code string) (repository.Link, error) { return repository.Link{}, repository.ErrNotFound },
			getByAny:  func(s string) (repository.Link, error) { return repository.Link{}, repository.ErrNotFound },
			incFn:     func(code string) (int64, error) { return 1, nil },
		}
		_, e := newTestHandler(t, stub)

		req := httptest.NewRequest(http.MethodPost, "/api/links", strings.NewReader(`{"url":"ftp://example.com/x"}`))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
		var body map[string]any
		decodeJSON(t, rec.Body.Bytes(), &body)
		assert.NotEmpty(t, body["error"])
	})

	t.Run("alias conflict returns 409", func(t *testing.T) {
		stub := &stubRepo{
			createErr: func(link repository.Link) error {
				return repository.ErrAliasConflict
			},
			getFn:    func(code string) (repository.Link, error) { return repository.Link{}, repository.ErrNotFound },
			getByAny: func(s string) (repository.Link, error) { return repository.Link{}, repository.ErrNotFound },
			incFn:    func(code string) (int64, error) { return 1, nil },
		}
		_, e := newTestHandler(t, stub)

		req := httptest.NewRequest(http.MethodPost, "/api/links", strings.NewReader(`{"url":"https://example.com","alias":"taken"}`))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusConflict, rec.Code)
		var body map[string]any
		decodeJSON(t, rec.Body.Bytes(), &body)
		assert.Equal(t, "alias already in use", body["error"])
	})

	t.Run("db error returns 500", func(t *testing.T) {
		stub := &stubRepo{
			createErr: func(link repository.Link) error {
				return errors.New("disk on fire")
			},
			getFn:    func(code string) (repository.Link, error) { return repository.Link{}, repository.ErrNotFound },
			getByAny: func(s string) (repository.Link, error) { return repository.Link{}, repository.ErrNotFound },
			incFn:    func(code string) (int64, error) { return 1, nil },
		}
		_, e := newTestHandler(t, stub)

		req := httptest.NewRequest(http.MethodPost, "/api/links", strings.NewReader(`{"url":"https://example.com"}`))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
		var body map[string]any
		decodeJSON(t, rec.Body.Bytes(), &body)
		assert.Equal(t, "internal server error", body["error"])
	})
}

func TestHandler_Redirect(t *testing.T) {
	t.Run("redirects with 302 and Location", func(t *testing.T) {
		stub := &stubRepo{
			createErr: func(link repository.Link) error { return nil },
			getFn:     func(code string) (repository.Link, error) { return repository.Link{}, repository.ErrNotFound },
			getByAny: func(s string) (repository.Link, error) {
				return repository.Link{Code: s, URL: "https://example.com/landing", Clicks: 5, CreatedAt: time.Now().UTC()}, nil
			},
			incFn: func(code string) (int64, error) { return 6, nil },
		}
		_, e := newTestHandler(t, stub)

		req := httptest.NewRequest(http.MethodGet, "/abc1234", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusFound, rec.Code)
		assert.Equal(t, "https://example.com/landing", rec.Header().Get("Location"))
	})

	t.Run("unknown code returns 404", func(t *testing.T) {
		stub := &stubRepo{
			createErr: func(link repository.Link) error { return nil },
			getFn:     func(code string) (repository.Link, error) { return repository.Link{}, repository.ErrNotFound },
			getByAny:  func(s string) (repository.Link, error) { return repository.Link{}, repository.ErrNotFound },
			incFn:     func(code string) (int64, error) { return 0, repository.ErrNotFound },
		}
		_, e := newTestHandler(t, stub)

		req := httptest.NewRequest(http.MethodGet, "/missing", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusNotFound, rec.Code)
		var body map[string]any
		decodeJSON(t, rec.Body.Bytes(), &body)
		assert.Equal(t, "link not found", body["error"])
	})
}

func TestHandler_GetLink(t *testing.T) {
	t.Run("returns link metadata", func(t *testing.T) {
		now := time.Now().UTC().Truncate(time.Second)
		stub := &stubRepo{
			createErr: func(link repository.Link) error { return nil },
			getFn:     func(code string) (repository.Link, error) { return repository.Link{}, repository.ErrNotFound },
			getByAny: func(s string) (repository.Link, error) {
				return repository.Link{Code: "abc1234", URL: "https://example.com", Clicks: 7, CreatedAt: now}, nil
			},
			incFn: func(code string) (int64, error) { return 1, nil },
		}
		_, e := newTestHandler(t, stub)

		req := httptest.NewRequest(http.MethodGet, "/api/links/abc1234", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		var body map[string]any
		decodeJSON(t, rec.Body.Bytes(), &body)
		assert.Equal(t, "abc1234", body["code"])
		assert.Equal(t, "https://example.com", body["url"])
		assert.Equal(t, float64(7), body["clicks"])
		assert.Equal(t, "http://localhost:8080/abc1234", body["short_url"])
		assert.Equal(t, now.Format(time.RFC3339), body["created_at"])
	})

	t.Run("unknown code returns 404", func(t *testing.T) {
		stub := &stubRepo{
			createErr: func(link repository.Link) error { return nil },
			getFn:     func(code string) (repository.Link, error) { return repository.Link{}, repository.ErrNotFound },
			getByAny:  func(s string) (repository.Link, error) { return repository.Link{}, repository.ErrNotFound },
			incFn:     func(code string) (int64, error) { return 0, repository.ErrNotFound },
		}
		_, e := newTestHandler(t, stub)

		req := httptest.NewRequest(http.MethodGet, "/api/links/missing", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusNotFound, rec.Code)
		var body map[string]any
		decodeJSON(t, rec.Body.Bytes(), &body)
		assert.Equal(t, "link not found", body["error"])
	})
}
