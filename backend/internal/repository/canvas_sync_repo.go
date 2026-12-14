package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type canvasSyncRepository struct {
	db     *sql.DB
	client *s3.Client
	bucket string
	prefix string
}

func NewCanvasSyncRepository(db *sql.DB, cfg *config.Config) (service.CanvasSyncRepository, error) {
	repo := &canvasSyncRepository{db: db}
	if cfg.CanvasStorage.Active() {
		client, err := newS3Client(context.Background(), s3ClientParams{
			Endpoint: cfg.CanvasStorage.Endpoint, Region: cfg.CanvasStorage.Region,
			AccessKeyID: cfg.CanvasStorage.AccessKeyID, SecretAccessKey: cfg.CanvasStorage.SecretAccessKey,
			ForcePathStyle: cfg.CanvasStorage.ForcePathStyle,
		})
		if err != nil {
			return nil, err
		}
		repo.client = client
		repo.bucket = cfg.CanvasStorage.Bucket
		repo.prefix = cfg.CanvasStorage.Prefix
	}
	return repo, nil
}

func (r *canvasSyncRepository) GetManifest(ctx context.Context, userID int64, domain string) (*service.CanvasSyncManifest, error) {
	manifest := &service.CanvasSyncManifest{}
	err := r.db.QueryRowContext(ctx, `SELECT version, data, updated_at FROM canvas_sync_manifests WHERE user_id=$1 AND domain=$2`, userID, domain).
		Scan(&manifest.Version, &manifest.Data, &manifest.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return &service.CanvasSyncManifest{Data: json.RawMessage(`{}`)}, nil
	}
	if err != nil {
		return nil, err
	}
	return manifest, nil
}

func (r *canvasSyncRepository) PutManifest(ctx context.Context, userID int64, domain string, version int64, data json.RawMessage) (*service.CanvasSyncManifest, error) {
	manifest := &service.CanvasSyncManifest{Data: data}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var lockedID int64
	if err := tx.QueryRowContext(ctx, `SELECT id FROM users WHERE id=$1 FOR UPDATE`, userID).Scan(&lockedID); err != nil {
		return nil, err
	}
	// 首次提交只插入，后续提交只更新匹配版本的行；账号行锁保证同账号写入串行。
	if version == 0 {
		err = tx.QueryRowContext(ctx, `
INSERT INTO canvas_sync_manifests (user_id, domain, version, data)
VALUES ($1, $2, 1, $3::jsonb)
ON CONFLICT (user_id, domain) DO NOTHING
RETURNING version, updated_at`, userID, domain, string(data)).Scan(&manifest.Version, &manifest.UpdatedAt)
	} else {
		err = tx.QueryRowContext(ctx, `
UPDATE canvas_sync_manifests
SET version = version + 1, data = $4::jsonb, updated_at = NOW()
WHERE user_id = $1 AND domain = $2 AND version = $3
RETURNING version, updated_at`, userID, domain, version, string(data)).Scan(&manifest.Version, &manifest.UpdatedAt)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrCanvasSyncConflict
	}
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return manifest, nil
}
