package integration_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/phihdn/golink/internal/config"
)

func TestSwaggerDoc(t *testing.T) {
	srv, _ := newServer(t, config.Config{})

	req := httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "/health-check")
	assert.Contains(t, rec.Body.String(), "/v1/gen-pass")
	assert.Contains(t, rec.Body.String(), "/v1/links/shorten")
}

func TestSwaggerDoc_UsesConfiguredHostAndBasePath(t *testing.T) {
	srv, _ := newServer(t, config.Config{Hostname: "ebvn.top", BasePath: "/golink"})

	req := httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	var spec struct {
		Host     string `json:"host"`
		BasePath string `json:"basePath"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &spec))
	assert.Equal(t, "ebvn.top", spec.Host)
	assert.Equal(t, "/golink", spec.BasePath)
}
