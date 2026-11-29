package config

import (
	"strings"

	"github.com/google/uuid"
	"github.com/spf13/viper"
)

type Config struct {
	Port        string `mapstructure:"PORT"`
	ServiceName string `mapstructure:"SERVICE_NAME"`
	InstanceID  string `mapstructure:"INSTANCE_ID"`
	// Hostname is the public host clients use to reach the app, e.g. "ebvn.top".
	// Swagger sends its requests there. Empty means the host serving the docs page.
	Hostname string `mapstructure:"APP_HOSTNAME"`
	// BasePath is the public path prefix a reverse proxy puts in front of the app,
	// e.g. "/golink". Swagger prepends it to every route.
	BasePath string `mapstructure:"APP_BASE_PATH"`
}

func Load() (Config, error) {
	v := viper.New()
	v.AutomaticEnv()
	v.SetDefault("PORT", "8080")
	v.SetDefault("SERVICE_NAME", "golink")
	v.SetDefault("INSTANCE_ID", "")
	v.SetDefault("APP_HOSTNAME", "")
	v.SetDefault("APP_BASE_PATH", "/")

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, err
	}

	cfg.Hostname = strings.TrimSpace(cfg.Hostname)
	cfg.BasePath = strings.TrimSpace(cfg.BasePath)
	if cfg.BasePath == "" {
		cfg.BasePath = "/"
	}
	cfg.InstanceID = strings.TrimSpace(cfg.InstanceID)
	if cfg.InstanceID == "" {
		cfg.InstanceID = uuid.NewString()
	}
	return cfg, nil
}
