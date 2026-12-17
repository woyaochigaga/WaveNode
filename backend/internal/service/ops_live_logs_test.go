package service

import (
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/stretchr/testify/require"
)

func TestLiveLogsIncludeNonPersistedInfoAndRedact(t *testing.T) {
	sink := NewOpsSystemLogSink(nil)
	defer sink.cancel()
	sink.WriteLogEvent(&logger.LogEvent{Level: "info", Message: "Authorization: Bearer live-secret", Fields: map[string]any{
		"component": "http.access", "request_id": "test-request", "api_key": "secret-key", "account_id": int64(42),
	}})
	batch := sink.live.read("", OpsSystemLogFilter{RequestID: "test-request"})
	require.Len(t, batch.Logs, 1)
	require.Empty(t, sink.queue, "实时日志不能自动扩大数据库入库范围")
	raw, err := json.Marshal(batch)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "live-secret")
	require.NotContains(t, string(raw), "secret-key")
	require.Equal(t, "http.access", batch.Logs[0].Component)
	require.Empty(t, sink.live.read(batch.Cursor, OpsSystemLogFilter{}).Logs)
}

func TestLiveLogsResumeGapAndFilter(t *testing.T) {
	var buffer opsLiveLogBuffer
	initial := buffer.read("", OpsSystemLogFilter{})
	for i := 0; i < liveLogCapacity+20; i++ {
		buffer.append(&logger.LogEvent{Level: "error", Message: "upstream failed", Fields: map[string]any{"account_id": int64(7), "model": "gpt-custom"}}, "node")
	}
	account := int64(7)
	filter := OpsSystemLogFilter{AccountID: &account, Model: "gpt-custom", Query: "UPSTREAM"}
	batch := buffer.read(initial.Cursor, filter)
	require.True(t, batch.Gap)
	require.Len(t, batch.Logs, 100)
	next := buffer.read(batch.Cursor, filter)
	require.False(t, next.Gap)
	require.Greater(t, next.Logs[0].ID, batch.Logs[len(batch.Logs)-1].ID)
	require.True(t, buffer.read("old-instance:1", filter).Gap)
	require.Empty(t, buffer.read("", OpsSystemLogFilter{Level: "info"}).Logs)
}

func TestLiveLogsCopyAndBoundDetails(t *testing.T) {
	var buffer opsLiveLogBuffer
	extra := map[string]any{"nested": map[string]any{"value": "before"}}
	buffer.append(&logger.LogEvent{Message: strings.Repeat("x", 12000), Fields: extra}, "node")
	extra["nested"].(map[string]any)["value"] = "after"
	row := buffer.read("", OpsSystemLogFilter{}).Logs[0]
	require.LessOrEqual(t, len(row.Message), 8200)
	require.Equal(t, "before", row.Extra["nested"].(map[string]any)["value"])
	buffer.append(&logger.LogEvent{Fields: map[string]any{"huge": strings.Repeat("x", 12000)}}, "node")
	rows := buffer.read("", OpsSystemLogFilter{}).Logs
	require.Equal(t, true, rows[1].Extra["truncated"])
}

func TestLiveLogsConcurrentReadersAndWriters(t *testing.T) {
	var buffer opsLiveLogBuffer
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cursor := ""
			for j := 0; j < 100; j++ {
				buffer.append(&logger.LogEvent{Message: "parallel"}, "node")
				batch := buffer.read(cursor, OpsSystemLogFilter{})
				_, _ = json.Marshal(batch)
				cursor = batch.Cursor
			}
		}()
	}
	wg.Wait()
}
