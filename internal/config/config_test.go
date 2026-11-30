package config

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_Defaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("SERVICE_NAME", "")
	t.Setenv("INSTANCE_ID", "")
	t.Setenv("APP_HOSTNAME", "")
	t.Setenv("APP_BASE_PATH", "")

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, "golink", cfg.ServiceName)
	assert.Empty(t, cfg.Hostname)
	assert.Equal(t, "/", cfg.BasePath)
	_, parseErr := uuid.Parse(cfg.InstanceID)
	assert.NoError(t, parseErr, "instance id should be a generated UUID")
}

func TestLoad_FromEnv(t *testing.T) {
	t.Setenv("PORT", "9090")
	t.Setenv("SERVICE_NAME", "my_service")
	t.Setenv("INSTANCE_ID", "instance-1")
	t.Setenv("APP_HOSTNAME", " ebvn.top ")
	t.Setenv("APP_BASE_PATH", "/golink")

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, Config{
		Port:        "9090",
		ServiceName: "my_service",
		InstanceID:  "instance-1",
		Hostname:    "ebvn.top",
		BasePath:    "/golink",
	}, cfg)
}
