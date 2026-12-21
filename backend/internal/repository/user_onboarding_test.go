package repository

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func TestUserOnboarding(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	defer db.Close()
	// 模拟迁移后的存量账号和新建账号，管理员不参与普通用户引导。
	_, err = db.Exec(`CREATE TABLE users (id INTEGER PRIMARY KEY, role TEXT, deleted_at TEXT,
		onboarding_pending BOOLEAN NOT NULL DEFAULT TRUE);
		INSERT INTO users (id, role, onboarding_pending) VALUES (1, 'user', FALSE);
		INSERT INTO users (id, role) VALUES (2, 'user'), (3, 'user'), (4, 'admin');`)
	require.NoError(t, err)
	repo := &userRepository{sql: db}
	ctx := context.Background()
	check := func(id int64, expected bool) {
		t.Helper()
		pending, err := repo.OnboardingPending(ctx, id)
		require.NoError(t, err)
		require.Equal(t, expected, pending)
	}
	check(1, false)
	check(2, true)
	check(4, false)
	require.NoError(t, repo.DismissOnboarding(ctx, 2))
	require.NoError(t, repo.DismissOnboarding(ctx, 2))
	check(2, false)
	check(3, true)
}
