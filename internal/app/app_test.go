package app

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestApp(t *testing.T) (*App, *httptest.Server) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "integration.db")
	cfg := Config{
		Port:    "0",
		BaseURL: "http://127.0.0.1:9999",
		DBPath:  dbPath,
	}
	a, err := New(cfg)
	require.NoError(t, err)
	srv := httptest.NewServer(a.Echo)
	t.Cleanup(func() {
		srv.Close()
		a.Close()
	})
	return a, srv
}

func TestIntegration_CreateRedirectInfo(t *testing.T) {
	t.Run("full flow", func(t *testing.T) {
		_, srv := newTestApp(t)

		// Client that does not follow redirects.
		client := &http.Client{
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}

		// Create.
		resp, err := client.Post(srv.URL+"/api/links", "application/json", strings.NewReader(`{"url":"https://example.com/landing"}`))
		require.NoError(t, err)
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		resp.Body.Close()
		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var created map[string]any
		require.NoError(t, json.Unmarshal(body, &created))
		code, ok := created["code"].(string)
		require.True(t, ok)
		require.NotEmpty(t, code)

		// Redirect.
		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/"+code, nil)
		resp, err = client.Do(req)
		require.NoError(t, err)
		resp.Body.Close()
		assert.Equal(t, http.StatusFound, resp.StatusCode)
		assert.Equal(t, "https://example.com/landing", resp.Header.Get("Location"))

		// Follow again so stats show 2 clicks.
		resp, err = client.Do(req)
		require.NoError(t, err)
		resp.Body.Close()

		// Stats.
		resp, err = client.Get(srv.URL + "/api/links/" + code)
		require.NoError(t, err)
		body, err = io.ReadAll(resp.Body)
		require.NoError(t, err)
		resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var info map[string]any
		require.NoError(t, json.Unmarshal(body, &info))
		assert.Equal(t, code, info["code"])
		assert.Equal(t, "https://example.com/landing", info["url"])
		assert.Equal(t, float64(2), info["clicks"])
		assert.Contains(t, info, "created_at")
	})
}

func TestIntegration_Errors(t *testing.T) {
	t.Run("invalid URL 400, unknown code 404, duplicate alias 409", func(t *testing.T) {
		_, srv := newTestApp(t)
		client := &http.Client{}

		// Bad URL.
		resp, err := client.Post(srv.URL+"/api/links", "application/json", strings.NewReader(`{"url":"not-a-url"}`))
		require.NoError(t, err)
		resp.Body.Close()
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

		// Unknown code.
		resp, err = client.Get(srv.URL + "/doesnotexist")
		require.NoError(t, err)
		resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)

		// Alias created.
		resp, err = client.Post(srv.URL+"/api/links", "application/json", strings.NewReader(`{"url":"https://example.com/a","alias":"my-alias"}`))
		require.NoError(t, err)
		resp.Body.Close()
		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		// Duplicate alias.
		resp, err = client.Post(srv.URL+"/api/links", "application/json", strings.NewReader(`{"url":"https://example.com/b","alias":"my-alias"}`))
		require.NoError(t, err)
		resp.Body.Close()
		assert.Equal(t, http.StatusConflict, resp.StatusCode)
	})
}

func TestIntegration_PersistenceAcrossRestart(t *testing.T) {
	t.Run("links persist across app restart", func(t *testing.T) {
		dbPath := filepath.Join(t.TempDir(), "persist.db")
		cfg := Config{Port: "0", BaseURL: "http://127.0.0.1:9999", DBPath: dbPath}

		a1, err := New(cfg)
		require.NoError(t, err)
		srv1 := httptest.NewServer(a1.Echo)
		resp, err := http.Post(srv1.URL+"/api/links", "application/json", strings.NewReader(`{"url":"https://example.com/persist"}`))
		require.NoError(t, err)
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		srv1.Close()
		a1.Close()

		var created map[string]any
		require.NoError(t, json.Unmarshal(body, &created))
		code, _ := created["code"].(string)
		require.NotEmpty(t, code)

		// Restart with same DB.
		a2, err := New(cfg)
		require.NoError(t, err)
		defer a2.Close()
		srv2 := httptest.NewServer(a2.Echo)
		defer srv2.Close()

		resp, err = http.Get(srv2.URL + "/api/links/" + code)
		require.NoError(t, err)
		body, _ = io.ReadAll(resp.Body)
		resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		var info map[string]any
		require.NoError(t, json.Unmarshal(body, &info))
		assert.Equal(t, "https://example.com/persist", info["url"])
	})
}
