package admin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestLiveLogsHandlerAuthorizationAndCancellation(t *testing.T) {
	sink := service.NewOpsSystemLogSink(nil)
	svc := service.NewOpsService(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, sink)
	h := NewOpsHandler(svc)
	sink.WriteLogEvent(&logger.LogEvent{Level: "error", Message: "failure for request", Fields: map[string]any{"request_id": "specific"}})
	for _, role := range []string{"user", service.RoleAdmin} {
		r := gin.New()
		r.Use(func(c *gin.Context) { c.Set(string(middleware.ContextKeyUserRole), role) }, middleware.AdminOnly())
		r.GET("/logs/stream", h.StreamSystemLogs)
		ctx, cancel := context.WithCancel(context.Background())
		cancel() // 首帧后立即退出，不等待长连接计时器。
		req := httptest.NewRequest(http.MethodGet, "/logs/stream?request_id=specific", nil).WithContext(ctx)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if role == service.RoleAdmin {
			require.Equal(t, http.StatusOK, w.Code)
			require.Contains(t, w.Body.String(), "failure for request")
			require.Equal(t, "no", w.Header().Get("X-Accel-Buffering"))
		} else {
			require.Equal(t, http.StatusForbidden, w.Code)
			require.NotContains(t, w.Body.String(), "failure for request")
		}
	}
	require.Zero(t, liveLogConnections.Load())
}
