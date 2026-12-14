package validate

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestURL_Valid(t *testing.T) {
	valid := []string{
		"https://example.com",
		"http://example.com",
		"https://example.com/path?q=1&r=2#frag",
		"http://sub.domain.example.com:8080/a/b",
		"https://example.com/very/long/path/" + strings.Repeat("x", 100),
	}
	for _, u := range valid {
		t.Run(u, func(t *testing.T) {
			require.NoError(t, URL(u))
		})
	}
}

func TestURL_Invalid(t *testing.T) {
	cases := []struct {
		name string
		url  string
	}{
		{"empty", ""},
		{"no scheme", "example.com/foo"},
		{"no host", "https://"},
		{"ftp scheme", "ftp://example.com/file"},
		{"javascript scheme", "javascript:alert(1)"},
		{"file scheme", "file:///etc/passwd"},
		{"huge url", "https://example.com/" + strings.Repeat("a", MaxURLLength)},
		{"spaces in host", "https://exa mple.com/"},
		{"malformed", "https://exa\x7f{}mple.com/"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := URL(tc.url)
			require.Error(t, err)
			assert.NotEmpty(t, err.Error())
		})
	}
}

func TestAlias(t *testing.T) {
	t.Run("valid aliases", func(t *testing.T) {
		for _, a := range []string{"abc", "my-alias", "my_alias", "A1-_z", strings.Repeat("x", 64)} {
			require.NoError(t, Alias(a))
		}
	})

	t.Run("too short", func(t *testing.T) {
		require.Error(t, Alias("ab"))
		require.Error(t, Alias(""))
	})

	t.Run("too long", func(t *testing.T) {
		require.Error(t, Alias(strings.Repeat("x", 65)))
	})

	t.Run("invalid characters", func(t *testing.T) {
		for _, a := range []string{"bad alias", "bad/alias", "bad.alias", "bad@alias"} {
			require.Error(t, Alias(a))
		}
	})
}
