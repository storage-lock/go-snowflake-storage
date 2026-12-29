package snowflake_storage

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	sql_based_storage "github.com/storage-lock/go-sql-based-storage"
	"github.com/storage-lock/go-storage"
	"github.com/stretchr/testify/assert"
)

// zzT4FixedTimeProvider 记录调用次数的固定时间源，用于验证
// SqlBasedStorageOptions.TimeProvider 在 snowflake_storage 上是否真的生效。
type zzT4FixedTimeProvider struct {
	value time.Time
	calls int
}

func (p *zzT4FixedTimeProvider) GetTime(ctx context.Context) (time.Time, error) {
	p.calls++
	return p.value, nil
}

var _ storage.TimeProvider = &zzT4FixedTimeProvider{}

// TestZZT4_TimeProviderPassthrough 注入的 TimeProvider 必须生效：GetTime 不得再查库。
func TestZZT4_TimeProviderPassthrough(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()
	// 构造函数会执行 Init 建表，这是唯一被允许的 SQL。
	mock.ExpectExec("CREATE TABLE").WillReturnResult(sqlmock.NewResult(0, 0))

	injected := time.Date(2026, 12, 25, 10, 20, 30, 123456789, time.UTC)
	provider := &zzT4FixedTimeProvider{value: injected}

	opts := sql_based_storage.NewSqlBasedStorageOptions().
		SetConnectionManager(storage.NewFixedSqlDBConnectionManager(db)).
		SetTimeProvider(provider)

	s, err := NewSnowflakeStorage(context.Background(), opts)
	assert.NoError(t, err)

	got, err := s.GetTime(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 1, provider.calls, "TimeProvider 未被调用：options 透传断了")
	assert.True(t, injected.Equal(got), "注入的时间源必须被原样采用：want=%v got=%v", injected, got)
}
