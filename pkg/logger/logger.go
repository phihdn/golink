// Package logger builds the app's zerolog logger from environment variables.
package logger

import (
	"fmt"
	"io"
	"time"

	"github.com/rs/zerolog"
	"github.com/spf13/viper"
)

const (
	FormatJSON    = "json"
	FormatConsole = "console"
)

// config holds the logger settings read from environment variables.
type config struct {
	Level  string `mapstructure:"LOG_LEVEL"`
	Format string `mapstructure:"LOG_FORMAT"`
}

func newConfig() (*config, error) {
	v := viper.New()
	v.SetDefault("LOG_LEVEL", "info")
	v.SetDefault("LOG_FORMAT", FormatJSON)

	for _, key := range []string{"LOG_LEVEL", "LOG_FORMAT"} {
		if err := v.BindEnv(key); err != nil {
			return nil, err
		}
	}

	cfg := &config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// New returns a logger that writes to w with a timestamp on every line.
// LOG_LEVEL (default info) drops lines below that level. LOG_FORMAT is json
// (default, one JSON object per line) or console (readable text for local runs).
func New(w io.Writer) (zerolog.Logger, error) {
	cfg, err := newConfig()
	if err != nil {
		return zerolog.Nop(), err
	}

	level, err := zerolog.ParseLevel(cfg.Level)
	if err != nil {
		return zerolog.Nop(), fmt.Errorf("invalid LOG_LEVEL %q: %w", cfg.Level, err)
	}

	switch cfg.Format {
	case FormatJSON:
	case FormatConsole:
		w = zerolog.ConsoleWriter{Out: w, TimeFormat: time.RFC3339}
	default:
		return zerolog.Nop(), fmt.Errorf(
			"invalid LOG_FORMAT %q: want %q or %q",
			cfg.Format,
			FormatJSON,
			FormatConsole,
		)
	}

	return zerolog.New(w).Level(level).With().Timestamp().Logger(), nil
}
