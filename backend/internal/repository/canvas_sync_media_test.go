//go:build unit

package repository

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/require"
)

type capturedCanvasObjectKey struct{ value string }

// Match 记录数据库写入的私有对象键，供读回测试校验使用。
func (key *capturedCanvasObjectKey) Match(value driver.Value) bool {
	key.value, _ = value.(string)
	return key.value != ""
}

func TestCanvasMediaUploadAndReadSamePrivateObject(t *testing.T) {
	content := []byte("canvas-media")
	var uploadPath, downloadPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		switch request.Method {
		case http.MethodPut:
			uploadPath = request.URL.Path
			body, err := io.ReadAll(request.Body)
			if err != nil || !bytes.Equal(content, body) {
				t.Errorf("uploaded media differs from source: %v", err)
			}
		case http.MethodGet:
			downloadPath = request.URL.Path
			_, _ = w.Write(content)
		default:
			t.Errorf("unexpected object request: %s", request.Method)
		}
	}))
	defer server.Close()
	client, err := newS3Client(context.Background(), s3ClientParams{Endpoint: server.URL, Region: "auto", AccessKeyID: "test", SecretAccessKey: "test", ForcePathStyle: true})
	require.NoError(t, err)
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	objectKey := &capturedCanvasObjectKey{}
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id FROM users WHERE id=\\$1 FOR UPDATE").WithArgs(int64(7)).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))
	mock.ExpectQuery("SELECT sha256 FROM canvas_sync_files").WithArgs(int64(7), "image:abc").WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery("SELECT COALESCE\\(SUM\\(byte_size\\), 0\\)").WithArgs(int64(7)).WillReturnRows(sqlmock.NewRows([]string{"used"}).AddRow(0))
	mock.ExpectExec("INSERT INTO canvas_sync_files").WithArgs(int64(7), "image:abc", objectKey, "image/png", int64(len(content)), sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	repo := &canvasSyncRepository{db: db, client: client, bucket: "private", prefix: "canvas/"}
	file, err := repo.PutFile(context.Background(), 7, "image:abc", "image/png", bytes.NewReader(content))
	require.NoError(t, err)
	require.EqualValues(t, len(content), file.Bytes)

	// 读取必须使用刚写入的私有对象键，且只由该账号的元数据查询得到。
	mock.ExpectQuery("SELECT storage_key, object_key, mime_type, byte_size, sha256 FROM canvas_sync_files WHERE user_id=\\$1 AND storage_key=\\$2").
		WithArgs(int64(7), "image:abc").WillReturnRows(sqlmock.NewRows([]string{"storage_key", "object_key", "mime_type", "byte_size", "sha256"}).AddRow("image:abc", objectKey.value, "image/png", len(content), file.SHA256))
	body, readFile, err := repo.OpenFile(context.Background(), 7, "image:abc")
	require.NoError(t, err)
	defer body.Close()
	read, err := io.ReadAll(body)
	require.NoError(t, err)
	require.Equal(t, content, read)
	require.Equal(t, file.SHA256, readFile.SHA256)
	require.Equal(t, uploadPath, downloadPath)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCanvasMediaDeleteRejectsManifestReference(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id FROM users WHERE id=\\$1 FOR UPDATE").WithArgs(int64(7)).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))
	mock.ExpectQuery("SELECT object_key FROM canvas_sync_files WHERE user_id=\\$1 AND storage_key=\\$2").
		WithArgs(int64(7), "image:abc").WillReturnRows(sqlmock.NewRows([]string{"object_key"}).AddRow("canvas/7/object"))
	mock.ExpectQuery("SELECT domain, data FROM canvas_sync_manifests WHERE user_id=\\$1").
		WithArgs(int64(7)).WillReturnRows(sqlmock.NewRows([]string{"domain", "data"}).AddRow("canvas", []byte(`{"projects":[{"storageKey":"image:abc"}]}`)))
	mock.ExpectRollback()
	repo := &canvasSyncRepository{db: db, client: &s3.Client{}, bucket: "private"}
	err = repo.DeleteFile(context.Background(), 7, "image:abc")
	require.ErrorIs(t, err, service.ErrCanvasFileReferenced)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCanvasMediaQuotaRejectsUploadWithoutMetadata(t *testing.T) {
	var uploaded, deleted int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		switch request.Method {
		case http.MethodPut:
			uploaded++
		case http.MethodDelete:
			deleted++
		default:
			t.Errorf("unexpected object request: %s", request.Method)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	client, err := newS3Client(context.Background(), s3ClientParams{Endpoint: server.URL, Region: "auto", AccessKeyID: "test", SecretAccessKey: "test", ForcePathStyle: true})
	require.NoError(t, err)
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id FROM users WHERE id=\\$1 FOR UPDATE").WithArgs(int64(7)).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))
	mock.ExpectQuery("SELECT sha256 FROM canvas_sync_files").WithArgs(int64(7), "image:abc").WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery("SELECT COALESCE\\(SUM\\(byte_size\\), 0\\)").WithArgs(int64(7)).WillReturnRows(sqlmock.NewRows([]string{"used"}).AddRow(service.CanvasAccountMaxBytes))
	mock.ExpectRollback()
	repo := &canvasSyncRepository{db: db, client: client, bucket: "private", prefix: "canvas/"}
	_, err = repo.PutFile(context.Background(), 7, "image:abc", "image/png", bytes.NewReader([]byte("file")))
	require.ErrorIs(t, err, service.ErrCanvasQuotaExceeded)
	require.Equal(t, 1, uploaded)
	require.Equal(t, 1, deleted)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCanvasMediaRetryKeepsExistingObject(t *testing.T) {
	var uploaded, deleted int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		switch request.Method {
		case http.MethodPut:
			uploaded++
		case http.MethodDelete:
			deleted++
		default:
			t.Errorf("unexpected object request: %s", request.Method)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	client, err := newS3Client(context.Background(), s3ClientParams{Endpoint: server.URL, Region: "auto", AccessKeyID: "test", SecretAccessKey: "test", ForcePathStyle: true})
	require.NoError(t, err)
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id FROM users WHERE id=\\$1 FOR UPDATE").WithArgs(int64(7)).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))
	mock.ExpectQuery("SELECT sha256 FROM canvas_sync_files").WithArgs(int64(7), "image:abc").WillReturnRows(sqlmock.NewRows([]string{"sha256"}).AddRow("3b9c358f36f0a31b6ad3e14f309c7cf198ac9246e8316f9ce543d5b19ac02b80"))
	mock.ExpectRollback()
	repo := &canvasSyncRepository{db: db, client: client, bucket: "private", prefix: "canvas/"}
	_, err = repo.PutFile(context.Background(), 7, "image:abc", "image/png", bytes.NewReader([]byte("file")))
	require.NoError(t, err)
	require.Equal(t, 1, uploaded)
	require.Equal(t, 1, deleted)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCanvasMediaReadFiltersByAccount(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	mock.ExpectQuery("SELECT storage_key, object_key, mime_type, byte_size, sha256 FROM canvas_sync_files WHERE user_id=\\$1 AND storage_key=\\$2").
		WithArgs(int64(9), "image:abc").WillReturnError(sql.ErrNoRows)
	repo := &canvasSyncRepository{db: db, client: &s3.Client{}, bucket: "private"}
	_, _, err = repo.OpenFile(context.Background(), 9, "image:abc")
	require.ErrorIs(t, err, service.ErrCanvasFileNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCanvasStorageReferenceChecksExactKey(t *testing.T) {
	manifest := map[string]any{
		"projects": []any{map[string]any{"metadata": map[string]any{"storageKey": "image:abc"}}},
		"note":     "image:abc-extra",
	}
	require.True(t, containsCanvasStorageKey(manifest, "image:abc"))
	require.False(t, containsCanvasStorageKey(manifest, "image:ab"))
}
