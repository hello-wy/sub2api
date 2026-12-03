package routes

import (
	_ "embed"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed pelican_preview.html
var pelicanPreviewPage []byte

// A real document gets its own CSP. A srcdoc frame inherits the main page's script nonce.
const pelicanPreviewPolicy = "sandbox allow-scripts; default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; media-src data: blob:; font-src data:; connect-src 'none'; frame-src 'none'; object-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'self'"

// RegisterCommonRoutes 注册通用路由（健康检查、状态等）
func RegisterCommonRoutes(r *gin.Engine) {
	// The shell contains no result data. The embedding page supplies a single result in memory.
	r.GET("/api/v1/pelican-preview", func(c *gin.Context) {
		c.Header("Content-Security-Policy", pelicanPreviewPolicy)
		c.Header("X-Frame-Options", "SAMEORIGIN")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("Cache-Control", "public, max-age=300, no-transform")
		c.Data(http.StatusOK, "text/html; charset=utf-8", pelicanPreviewPage)
	})

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Claude Code 遥测日志（忽略，直接返回200）
	r.POST("/api/event_logging/batch", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// Setup status endpoint (always returns needs_setup: false in normal mode)
	// This is used by the frontend to detect when the service has restarted after setup
	r.GET("/setup/status", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": gin.H{
				"needs_setup": false,
				"step":        "completed",
			},
		})
	})
}
