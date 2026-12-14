//go:build unit

package repository

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestCanvasManifestFirstSaveUpdateAndConflict(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	repo := &canvasSyncRepository{db: db}
	data := json.RawMessage(`{"projects":[],"deleted":[]}`)
	now := time.Now()

	// 首次提交创建版本 1；后续提交必须走带版本条件的 UPDATE。
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id FROM users WHERE id=\\$1 FOR UPDATE").WithArgs(int64(7)).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))
	mock.ExpectQuery("INSERT INTO canvas_sync_manifests").WithArgs(int64(7), "canvas", string(data)).WillReturnRows(sqlmock.NewRows([]string{"version", "updated_at"}).AddRow(1, now))
	mock.ExpectCommit()
	created, err := repo.PutManifest(context.Background(), 7, "canvas", 0, data)
	require.NoError(t, err)
	require.EqualValues(t, 1, created.Version)

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id FROM users WHERE id=\\$1 FOR UPDATE").WithArgs(int64(7)).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))
	mock.ExpectQuery("UPDATE canvas_sync_manifests").WithArgs(int64(7), "canvas", int64(1), string(data)).WillReturnRows(sqlmock.NewRows([]string{"version", "updated_at"}).AddRow(2, now))
	mock.ExpectCommit()
	updated, err := repo.PutManifest(context.Background(), 7, "canvas", 1, data)
	require.NoError(t, err)
	require.EqualValues(t, 2, updated.Version)

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id FROM users WHERE id=\\$1 FOR UPDATE").WithArgs(int64(7)).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))
	mock.ExpectQuery("UPDATE canvas_sync_manifests").WithArgs(int64(7), "canvas", int64(1), string(data)).WillReturnRows(sqlmock.NewRows([]string{"version", "updated_at"}))
	mock.ExpectRollback()
	_, err = repo.PutManifest(context.Background(), 7, "canvas", 1, data)
	require.ErrorIs(t, err, service.ErrCanvasSyncConflict)
	require.NoError(t, mock.ExpectationsWereMet())
}
