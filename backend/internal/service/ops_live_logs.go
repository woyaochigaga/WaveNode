package service

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/util/logredact"
	"github.com/google/uuid"
)

const liveLogCapacity = 512

// opsLiveLogBuffer 是当前实例的有限回放窗口；独立于落库策略，不阻塞业务等待浏览器消费。
type opsLiveLogBuffer struct {
	mu       sync.Mutex
	instance string
	sequence uint64
	rows     [liveLogCapacity]*OpsSystemLog
}

type OpsLiveLogBatch struct {
	Cursor string          `json:"cursor"`
	Gap    bool            `json:"gap"`
	Logs   []*OpsSystemLog `json:"logs"`
}

// append 只缓存脱敏后的副本，限制消息和扩展字段大小，避免请求正文长期驻留内存。
func (b *opsLiveLogBuffer) append(event *logger.LogEvent, host string) {
	fields := logredact.RedactMap(event.Fields)
	component := asString(fields["component"])
	if component == "" {
		component = event.Component
	}
	row := &OpsSystemLog{
		CreatedAt: event.Time, Host: host, Level: event.Level, Component: component,
		Message:   truncateString(logredact.RedactText(event.Message), 8192),
		RequestID: asString(fields["request_id"]), ClientRequestID: asString(fields["client_request_id"]),
		AccountID: asInt64Ptr(fields["account_id"]), Platform: asString(fields["platform"]), Model: asString(fields["model"]),
	}
	if row.CreatedAt.IsZero() {
		row.CreatedAt = time.Now().UTC()
	}
	// JSON 往返同时切断调用方对嵌套 map 的引用；超长详情只保留截断提示。
	if raw, err := json.Marshal(fields); err == nil && len(raw) <= 8192 {
		_ = json.Unmarshal(raw, &row.Extra)
	} else {
		row.Extra = map[string]any{"truncated": true}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.instance == "" {
		b.instance = uuid.NewString()
	}
	b.sequence++
	row.ID = int64(b.sequence)
	b.rows[(b.sequence-1)%liveLogCapacity] = row
}

// read 的 cursor 为实例编号:序号；重启、切换实例或窗口溢出时明确报告日志缺口。
func (b *opsLiveLogBuffer) read(cursor string, filter OpsSystemLogFilter) OpsLiveLogBatch {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.instance == "" {
		b.instance = uuid.NewString()
	}
	batch := OpsLiveLogBatch{Logs: []*OpsSystemLog{}}
	var after uint64
	if cursor == "" {
		if b.sequence > 100 {
			after = b.sequence - 100
		}
	} else {
		parts := strings.SplitN(cursor, ":", 2)
		var err error
		if len(parts) == 2 {
			after, err = strconv.ParseUint(parts[1], 10, 64)
		}
		if len(parts) != 2 || parts[0] != b.instance || err != nil || after > b.sequence {
			batch.Gap = true
			after = 0
		}
	}
	if b.sequence > liveLogCapacity && after < b.sequence-liveLogCapacity {
		batch.Gap = true
		after = b.sequence - liveLogCapacity
	}
	// 单帧最多扫描 100 条，游标跟随扫描位置，避免筛选后重复回放或跳过日志。
	end := min(b.sequence, after+100)
	for seq := after + 1; seq <= end; seq++ {
		row := b.rows[(seq-1)%liveLogCapacity]
		if row != nil && matchesLiveLog(row, filter) {
			batch.Logs = append(batch.Logs, row)
		}
	}
	batch.Cursor = fmt.Sprintf("%s:%d", b.instance, end)
	return batch
}

func matchesLiveLog(row *OpsSystemLog, f OpsSystemLogFilter) bool {
	if f.Level != "" && row.Level != f.Level || f.RequestID != "" && row.RequestID != f.RequestID ||
		f.Platform != "" && row.Platform != f.Platform || f.Model != "" && row.Model != f.Model ||
		f.AccountID != nil && (row.AccountID == nil || *row.AccountID != *f.AccountID) {
		return false
	}
	if f.Query != "" {
		extra, _ := json.Marshal(row.Extra)
		return strings.Contains(strings.ToLower(row.Message+" "+row.Component+" "+string(extra)), strings.ToLower(f.Query))
	}
	return true
}

func (s *OpsService) ReadLiveLogs(cursor string, filter OpsSystemLogFilter) OpsLiveLogBatch {
	return s.systemLogSink.live.read(cursor, filter)
}

func (s *OpsService) LiveLogsAvailable() bool { return s != nil && s.systemLogSink != nil }
