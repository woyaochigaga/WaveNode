package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"time"
)

var ErrCanvasSyncConflict = errors.New("canvas sync version conflict")
var ErrCanvasFileTooLarge = errors.New("canvas file exceeds 200 MB")
var ErrCanvasQuotaExceeded = errors.New("canvas storage quota exceeds 5 GB")
var ErrCanvasFileConflict = errors.New("canvas storage key already has different content")
var ErrCanvasStorageUnavailable = errors.New("canvas media storage is not configured")
var ErrCanvasFileNotFound = errors.New("canvas file not found")
var ErrCanvasFileReferenced = errors.New("canvas file is still referenced by a manifest")

const CanvasFileMaxBytes int64 = 200 * 1024 * 1024
const CanvasAccountMaxBytes int64 = 5 * 1024 * 1024 * 1024

// CanvasSyncFile 描述某账号上传的一个私有媒体文件。
type CanvasSyncFile struct {
	StorageKey string `json:"storageKey"`
	MimeType   string `json:"mimeType"`
	Bytes      int64  `json:"bytes"`
	SHA256     string `json:"sha256"`
}

// CanvasSyncManifest 是单个用户、单个业务域的云端清单。
type CanvasSyncManifest struct {
	Version   int64           `json:"version"`
	Data      json.RawMessage `json:"data"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// CanvasSyncRepository 对清单使用原子版本比较，防止两台设备静默覆盖彼此修改。
type CanvasSyncRepository interface {
	GetManifest(ctx context.Context, userID int64, domain string) (*CanvasSyncManifest, error)
	PutManifest(ctx context.Context, userID int64, domain string, version int64, data json.RawMessage) (*CanvasSyncManifest, error)
	ListFiles(ctx context.Context, userID int64) ([]CanvasSyncFile, error)
	PutFile(ctx context.Context, userID int64, storageKey, mimeType string, body io.Reader) (*CanvasSyncFile, error)
	OpenFile(ctx context.Context, userID int64, storageKey string) (io.ReadCloser, *CanvasSyncFile, error)
	DeleteFile(ctx context.Context, userID int64, storageKey string) error
}
