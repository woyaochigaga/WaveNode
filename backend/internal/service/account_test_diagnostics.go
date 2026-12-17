package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/util/logredact"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const accountTestTraceKey = "account_test_trace"
const accountTestAdminKey = "account_test_admin_diagnostics"

// EnableAccountTestDiagnostics 仅由已验证管理员身份的 handler 调用，不能由请求参数开启。
func EnableAccountTestDiagnostics(c *gin.Context) { c.Set(accountTestAdminKey, true) }

// AccountTestDiagnostic 是同步返回给管理员并写入系统日志的同一条诊断记录。
type AccountTestDiagnostic struct {
	RequestID      string `json:"request_id"`
	Time           string `json:"time"`
	ElapsedMs      int64  `json:"elapsed_ms"`
	Stage          string `json:"stage"`
	Level          string `json:"level"`
	Message        string `json:"message"`
	AccountID      int64  `json:"account_id,omitempty"`
	AccountName    string `json:"account_name,omitempty"`
	Platform       string `json:"platform,omitempty"`
	RequestedModel string `json:"requested_model,omitempty"`
	UpstreamModel  string `json:"upstream_model,omitempty"`
}

type accountTestTrace struct {
	started       time.Time
	requestID     string
	account       *Account
	model         string
	upstreamModel string
	firstContent  bool
}

// beginTestTrace 复用分组测试的追踪状态，保证选路和实际请求使用同一个编号。
func (s *AccountTestService) beginTestTrace(c *gin.Context, model string) *accountTestTrace {
	if value, ok := c.Get(accountTestTraceKey); ok {
		return value.(*accountTestTrace)
	}
	id, _ := c.Request.Context().Value(ctxkey.RequestID).(string)
	if id == "" {
		id = uuid.NewString()
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), ctxkey.RequestID, id))
	}
	trace := &accountTestTrace{started: time.Now(), requestID: id, model: model}
	c.Set(accountTestTraceKey, trace)
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("X-Accel-Buffering", "no")
	s.testDiagnostic(c, "validation", "info", "开始连接测试")
	return trace
}

// testDiagnostic 不记录凭证或请求正文；详细事件仅返回管理员，普通用户仅收到原有测试事件。
func (s *AccountTestService) testDiagnostic(c *gin.Context, stage, level, message string) {
	value, ok := c.Get(accountTestTraceKey)
	if !ok {
		return
	}
	trace := value.(*accountTestTrace)
	d := &AccountTestDiagnostic{
		RequestID: trace.requestID, Time: time.Now().UTC().Format(time.RFC3339Nano),
		ElapsedMs: time.Since(trace.started).Milliseconds(), Stage: stage, Level: level,
		Message:        truncateString(logredact.RedactText(message), 8192),
		RequestedModel: trace.model, UpstreamModel: trace.upstreamModel,
	}
	if trace.account != nil {
		d.AccountID, d.AccountName, d.Platform = trace.account.ID, logredact.RedactText(trace.account.Name), trace.account.Platform
	}
	logger.WriteSinkEvent(level, "audit.connection_test", d.Message, map[string]any{
		"request_id": d.RequestID, "account_id": d.AccountID, "account_name": d.AccountName,
		"platform": d.Platform, "model": d.RequestedModel, "upstream_model": d.UpstreamModel,
		"stage": stage, "latency_ms": d.ElapsedMs,
	})
	if admin, _ := c.Get(accountTestAdminKey); admin == true {
		s.sendEvent(c, TestEvent{Type: "diagnostic", Diagnostic: d})
	}
}

// traceTestEvent 将已有各平台事件转成一致的过程记录，不复制模型生成正文。
func (s *AccountTestService) traceTestEvent(c *gin.Context, event TestEvent) {
	value, ok := c.Get(accountTestTraceKey)
	if !ok {
		return
	}
	trace := value.(*accountTestTrace)
	switch event.Type {
	case "test_start":
		trace.upstreamModel = event.Model
		s.testDiagnostic(c, "request", "info", "准备上游请求，模型："+event.Model)
	case "status":
		if strings.TrimSpace(event.Text) != "" {
			s.testDiagnostic(c, "upstream", "info", event.Text)
		}
	case "content", "image", "audio", "video":
		if !trace.firstContent {
			trace.firstContent = true
			s.testDiagnostic(c, "response", "info", "收到上游首段内容")
		}
	case "error":
		s.testDiagnostic(c, "error", "error", event.Error)
	case "summary":
		if event.Result != nil {
			level := "info"
			if event.Result.Status != ConnectionTestStatusSuccess {
				level = "error"
			}
			s.testDiagnostic(c, event.Result.Stage, level, fmt.Sprintf("测试结束：%s；%s", event.Result.Status, event.Result.Message))
		}
	}
}
