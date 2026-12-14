package code

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerate_Length(t *testing.T) {
	t.Run("default length is 7", func(t *testing.T) {
		got, err := Default()
		require.NoError(t, err)
		assert.Len(t, got, DefaultLength)
	})

	t.Run("custom lengths", func(t *testing.T) {
		for _, n := range []int{1, 3, 10, 32} {
			got, err := Generate(n)
			require.NoError(t, err)
			assert.Len(t, got, n)
		}
	})
}

func TestGenerate_OnlyBase62Characters(t *testing.T) {
	t.Run("all bytes in alphabet", func(t *testing.T) {
		for i := 0; i < 200; i++ {
			got, err := Generate(DefaultLength)
			require.NoError(t, err)
			for _, r := range got {
				assert.Contains(t, Alphabet, string(r))
			}
		}
	})
}

func TestGenerate_UniquenessOverThousands(t *testing.T) {
	t.Run("no repeated codes over 5000 generations", func(t *testing.T) {
		seen := make(map[string]bool, 5000)
		for i := 0; i < 5000; i++ {
			got, err := Generate(DefaultLength)
			require.NoError(t, err)
			assert.False(t, seen[got], "duplicate code %s", got)
			seen[got] = true
		}
	})
}

func TestGenerate_NegativeLength(t *testing.T) {
	t.Run("returns error for non-positive length", func(t *testing.T) {
		for _, n := range []int{0, -1, -100} {
			_, err := Generate(n)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "positive")
		}
	})
}

func TestAlphabet_IsBase62(t *testing.T) {
	t.Run("contains only unique base62 chars", func(t *testing.T) {
		assert.Len(t, Alphabet, 62)
		seen := map[byte]bool{}
		for i := 0; i < len(Alphabet); i++ {
			b := Alphabet[i]
			assert.True(t, (b >= '0' && b <= '9') || (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z'))
			assert.False(t, seen[b])
			seen[b] = true
		}
	})
}
