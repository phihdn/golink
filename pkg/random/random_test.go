package random_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/phihdn/golink/pkg/random"
)

func TestGenerator_String(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		length int
	}{
		{name: "zero length", length: 0},
		{name: "short", length: 1},
		{name: "normal", length: 16},
		{name: "long", length: 256},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s, err := random.New().String(tc.length)

			require.NoError(t, err)
			assert.Len(t, s, tc.length)
			for _, r := range s {
				assert.True(
					t,
					strings.ContainsRune(random.Charset, r),
					"unexpected character %q",
					r,
				)
			}
		})
	}
}

func TestGenerator_String_IsRandom(t *testing.T) {
	t.Parallel()

	gen := random.New()

	first, err := gen.String(32)
	require.NoError(t, err)
	second, err := gen.String(32)
	require.NoError(t, err)

	assert.NotEqual(t, first, second)
}
