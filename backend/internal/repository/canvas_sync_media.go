package repository

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func (r *canvasSyncRepository) ListFiles(ctx context.Context, userID int64) ([]service.CanvasSyncFile, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT storage_key, mime_type, byte_size, sha256 FROM canvas_sync_files WHERE user_id=$1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	files := make([]service.CanvasSyncFile, 0)
	for rows.Next() {
		var file service.CanvasSyncFile
		if err := rows.Scan(&file.StorageKey, &file.MimeType, &file.Bytes, &file.SHA256); err != nil {
			return nil, err
		}
		files = append(files, file)
	}
	return files, rows.Err()
}

// PutFile 先把有限大小的请求体落到临时文件，再上传到私有桶；账号行锁串行核算配额。
func (r *canvasSyncRepository) PutFile(ctx context.Context, userID int64, storageKey, mimeType string, body io.Reader) (*service.CanvasSyncFile, error) {
	if r.client == nil {
		return nil, service.ErrCanvasStorageUnavailable
	}
	temp, err := os.CreateTemp("", "canvas-upload-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(temp.Name())
	defer temp.Close()
	hash := sha256.New()
	size, err := io.Copy(io.MultiWriter(temp, hash), io.LimitReader(body, service.CanvasFileMaxBytes+1))
	if err != nil {
		return nil, err
	}
	if size > service.CanvasFileMaxBytes {
		return nil, service.ErrCanvasFileTooLarge
	}
	file := &service.CanvasSyncFile{StorageKey: storageKey, MimeType: mimeType, Bytes: size, SHA256: hex.EncodeToString(hash.Sum(nil))}
	keyHash := sha256.Sum256([]byte(storageKey))
	// 每次上传使用独立对象名，避免删除旧版本时误删并发重传的新文件。
	nonce := make([]byte, 16)
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	objectKey := path.Join(strings.Trim(r.prefix, "/"), fmt.Sprint(userID), hex.EncodeToString(keyHash[:]), file.SHA256+"-"+hex.EncodeToString(nonce))
	if _, err := temp.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	_, err = r.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: &r.bucket, Key: &objectKey, Body: temp, ContentLength: &size, ContentType: &mimeType,
	})
	if err != nil {
		return nil, fmt.Errorf("upload canvas file: %w", err)
	}

	// 若新文件不能进入元数据表，删除本次上传的对象；数据库已有同内容时仍使用旧对象。
	removeObject := true
	defer func() {
		if removeObject {
			cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()
			_, _ = r.client.DeleteObject(cleanupCtx, &s3.DeleteObjectInput{Bucket: &r.bucket, Key: &objectKey})
		}
	}()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var lockedID int64
	if err := tx.QueryRowContext(ctx, `SELECT id FROM users WHERE id=$1 FOR UPDATE`, userID).Scan(&lockedID); err != nil {
		return nil, err
	}
	var oldHash string
	err = tx.QueryRowContext(ctx, `SELECT sha256 FROM canvas_sync_files WHERE user_id=$1 AND storage_key=$2`, userID, storageKey).Scan(&oldHash)
	if err == nil {
		if oldHash == file.SHA256 {
			return file, nil
		}
		return nil, service.ErrCanvasFileConflict
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	var used int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(byte_size), 0) FROM canvas_sync_files WHERE user_id=$1`, userID).Scan(&used); err != nil {
		return nil, err
	}
	if size > service.CanvasAccountMaxBytes-used {
		return nil, service.ErrCanvasQuotaExceeded
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO canvas_sync_files (user_id, storage_key, object_key, mime_type, byte_size, sha256) VALUES ($1,$2,$3,$4,$5,$6)`, userID, storageKey, objectKey, mimeType, size, file.SHA256); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		removeObject = false
		return nil, err
	}
	removeObject = false
	return file, nil
}

func (r *canvasSyncRepository) OpenFile(ctx context.Context, userID int64, storageKey string) (io.ReadCloser, *service.CanvasSyncFile, error) {
	if r.client == nil {
		return nil, nil, service.ErrCanvasStorageUnavailable
	}
	var file service.CanvasSyncFile
	var objectKey string
	err := r.db.QueryRowContext(ctx, `SELECT storage_key, object_key, mime_type, byte_size, sha256 FROM canvas_sync_files WHERE user_id=$1 AND storage_key=$2`, userID, storageKey).
		Scan(&file.StorageKey, &objectKey, &file.MimeType, &file.Bytes, &file.SHA256)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, service.ErrCanvasFileNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	result, err := r.client.GetObject(ctx, &s3.GetObjectInput{Bucket: &r.bucket, Key: &objectKey})
	if err != nil {
		return nil, nil, err
	}
	return result.Body, &file, nil
}

// DeleteFile 在同一账号行锁下检查两个清单，避免与清单提交并发时删掉仍在使用的媒体。
func (r *canvasSyncRepository) DeleteFile(ctx context.Context, userID int64, storageKey string) error {
	if r.client == nil {
		return service.ErrCanvasStorageUnavailable
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var lockedID int64
	if err := tx.QueryRowContext(ctx, `SELECT id FROM users WHERE id=$1 FOR UPDATE`, userID).Scan(&lockedID); err != nil {
		return err
	}
	var objectKey string
	err = tx.QueryRowContext(ctx, `SELECT object_key FROM canvas_sync_files WHERE user_id=$1 AND storage_key=$2`, userID, storageKey).Scan(&objectKey)
	if errors.Is(err, sql.ErrNoRows) {
		return service.ErrCanvasFileNotFound
	}
	if err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `SELECT domain, data FROM canvas_sync_manifests WHERE user_id=$1`, userID)
	if err != nil {
		return err
	}
	domains := make(map[string]bool)
	for rows.Next() {
		var domain string
		var raw []byte
		if err := rows.Scan(&domain, &raw); err != nil {
			rows.Close()
			return err
		}
		domains[domain] = true
		var data any
		if err := json.Unmarshal(raw, &data); err != nil {
			rows.Close()
			return err
		}
		if containsCanvasStorageKey(data, storageKey) {
			rows.Close()
			return service.ErrCanvasFileReferenced
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	if !domains["canvas"] || !domains["assets"] {
		return service.ErrCanvasFileReferenced
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM canvas_sync_files WHERE user_id=$1 AND storage_key=$2`, userID, storageKey); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	_, _ = r.client.DeleteObject(cleanupCtx, &s3.DeleteObjectInput{Bucket: &r.bucket, Key: &objectKey})
	return nil
}

func containsCanvasStorageKey(value any, storageKey string) bool {
	switch item := value.(type) {
	case string:
		return item == storageKey
	case []any:
		for _, child := range item {
			if containsCanvasStorageKey(child, storageKey) {
				return true
			}
		}
	case map[string]any:
		for _, child := range item {
			if containsCanvasStorageKey(child, storageKey) {
				return true
			}
		}
	}
	return false
}
