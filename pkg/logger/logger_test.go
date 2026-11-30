package logger_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/phihdn/golink/pkg/logger"
)

// The tests set env vars with t.Setenv, so they cannot run in parallel.

func TestNew_Defaults(t *testing.T) {
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("LOG_FORMAT", "")

	var out bytes.Buffer
	l, err := logger.New(&out)
	require.NoError(t, err)

	l.Debug().Msg("hidden")
	l.Info().Str("code", "abc1234").Msg("shown")

	var entry map[string]any
	require.NoError(
		t,
		json.Unmarshal(out.Bytes(), &entry),
		"default format is one JSON line, debug is dropped",
	)
	assert.Equal(t, "info", entry["level"])
	assert.Equal(t, "shown", entry["message"])
	assert.Equal(t, "abc1234", entry["code"])
	assert.NotEmpty(t, entry["time"])
}

func TestNew_DebugLevel(t *testing.T) {
	t.Setenv("LOG_LEVEL", "debug")

	var out bytes.Buffer
	l, err := logger.New(&out)
	require.NoError(t, err)

	l.Debug().Msg("shown")

	assert.Contains(t, out.String(), `"level":"debug"`)
}

func TestNew_ErrorLevelDropsInfo(t *testing.T) {
	t.Setenv("LOG_LEVEL", "error")

	var out bytes.Buffer
	l, err := logger.New(&out)
	require.NoError(t, err)

	l.Info().Msg("hidden")

	assert.Empty(t, out.String())
}

func TestNew_ConsoleFormat(t *testing.T) {
	t.Setenv("LOG_FORMAT", logger.FormatConsole)

	var out bytes.Buffer
	l, err := logger.New(&out)
	require.NoError(t, err)

	l.Info().Msg("shown")

	assert.Contains(t, out.String(), "shown")
	assert.False(t, json.Valid(out.Bytes()), "console format is plain text, not JSON")
}

func TestNew_InvalidConfig(t *testing.T) {
	testCases := []struct {
		name   string
		level  string
		format string
		errMsg string
	}{
		{name: "invalid level", level: "loud", errMsg: `invalid LOG_LEVEL "loud"`},
		{name: "invalid format", format: "xml", errMsg: `invalid LOG_FORMAT "xml"`},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("LOG_LEVEL", tc.level)
			t.Setenv("LOG_FORMAT", tc.format)

			_, err := logger.New(&bytes.Buffer{})

			assert.ErrorContains(t, err, tc.errMsg)
		})
	}
}
