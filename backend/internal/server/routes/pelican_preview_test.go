package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestPelicanPreviewHasAnIndependentSandboxPolicy(t *testing.T) {
	r := gin.New()
	r.Use(middleware.SecurityHeaders(config.CSPConfig{Enabled: true}, nil))
	RegisterCommonRoutes(r)
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		return w
	}
	preview := get("/api/v1/pelican-preview")
	require.Equal(t, http.StatusOK, preview.Code)
	require.Equal(t, "text/html; charset=utf-8", preview.Header().Get("Content-Type"))
	require.Equal(t, "SAMEORIGIN", preview.Header().Get("X-Frame-Options"))
	policy := preview.Header().Get("Content-Security-Policy")
	for _, directive := range []string{"sandbox allow-scripts;", "default-src 'none'", "script-src 'unsafe-inline'", "connect-src 'none'", "frame-src 'none'", "frame-ancestors 'self'"} {
		require.Contains(t, policy, directive)
	}
	require.NotContains(t, policy, "allow-same-origin")
	require.Contains(t, preview.Body.String(), "pelican-preview-ready")
	ordinary := get("/health")
	require.Contains(t, ordinary.Header().Get("Content-Security-Policy"), "'nonce-")
	require.Equal(t, "DENY", ordinary.Header().Get("X-Frame-Options"))
}
