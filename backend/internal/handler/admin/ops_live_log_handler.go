package admin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

var liveLogConnections atomic.Int32

// StreamSystemLogs 由 admin 路由保护；令牌走 Authorization，不放入 URL。
func (h *OpsHandler) StreamSystemLogs(c *gin.Context) {
	if !h.opsService.LiveLogsAvailable() {
		response.Error(c, http.StatusServiceUnavailable, "Live logs unavailable")
		return
	}
	if err := h.opsService.RequireMonitoringEnabled(c.Request.Context()); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	filter := service.OpsSystemLogFilter{
		Level: strings.TrimSpace(c.Query("level")), RequestID: strings.TrimSpace(c.Query("request_id")),
		Platform: strings.TrimSpace(c.Query("platform")), Model: strings.TrimSpace(c.Query("model")), Query: strings.TrimSpace(c.Query("q")),
	}
	if len(filter.Query) > 512 || len(filter.RequestID) > 128 || len(filter.Model) > 256 || len(c.Query("cursor")) > 128 {
		response.BadRequest(c, "Log filter too long")
		return
	}
	if raw := c.Query("account_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			response.BadRequest(c, "Invalid account_id")
			return
		}
		filter.AccountID = &id
	}
	// 每实例限制连接数；每分钟结束流让浏览器重新鉴权，及时响应权限或配置变化。
	if liveLogConnections.Add(1) > 20 {
		liveLogConnections.Add(-1)
		response.Error(c, http.StatusTooManyRequests, "Too many live log connections")
		return
	}
	defer liveLogConnections.Add(-1)
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache, no-store")
	c.Header("X-Accel-Buffering", "no")
	cursor := c.Query("cursor")
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	lifetime := time.NewTimer(time.Minute)
	defer lifetime.Stop()
	for {
		batch := h.opsService.ReadLiveLogs(cursor, filter)
		payload, err := json.Marshal(batch)
		if err != nil {
			return
		}
		// 支持的 HTTP writer 设置写超时，慢客户端不能无限占用连接。
		_ = http.NewResponseController(c.Writer).SetWriteDeadline(time.Now().Add(10 * time.Second))
		if _, err := fmt.Fprintf(c.Writer, "data: %s\n\n", payload); err != nil {
			return
		}
		c.Writer.Flush()
		cursor = batch.Cursor
		select {
		case <-c.Request.Context().Done():
			return
		case <-lifetime.C:
			return
		case <-ticker.C:
		}
	}
}
