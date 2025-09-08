package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ MessageLogsModel = (*customMessageLogsModel)(nil)

type (
	// MessageLogsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customMessageLogsModel.
	MessageLogsModel interface {
		messageLogsModel
		// 按状态统计数量
		CountByStatus(ctx context.Context, status string) (int64, error)
		// 获取平均处理时间
		GetAverageProcessTime(ctx context.Context) (float64, error)
		// 获取最大重试次数
		GetMaxRetryCount(ctx context.Context) (int64, error)
	}

	customMessageLogsModel struct {
		*defaultMessageLogsModel
	}
)

// NewMessageLogsModel returns a model for the database table.
func NewMessageLogsModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) MessageLogsModel {
	return &customMessageLogsModel{
		defaultMessageLogsModel: newMessageLogsModel(conn, c, opts...),
	}
}

// CountByStatus 按状态统计数量
func (m *customMessageLogsModel) CountByStatus(ctx context.Context, status string) (int64, error) {
	var count int64
	query := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE status = ?", m.table)
	err := m.QueryRowNoCacheCtx(ctx, &count, query, status)
	if err != nil {
		return 0, fmt.Errorf("count message logs by status failed: %w", err)
	}
	return count, nil
}

// GetAverageProcessTime 获取平均处理时间（毫秒）
func (m *customMessageLogsModel) GetAverageProcessTime(ctx context.Context) (float64, error) {
	var avgTime float64
	query := fmt.Sprintf("SELECT AVG(TIMESTAMPDIFF(MICROSECOND, created_at, processed_at) / 1000) FROM %s WHERE processed_at IS NOT NULL", m.table)
	err := m.QueryRowNoCacheCtx(ctx, &avgTime, query)
	if err != nil {
		return 0, fmt.Errorf("get average process time failed: %w", err)
	}
	return avgTime, nil
}

// GetMaxRetryCount 获取最大重试次数
func (m *customMessageLogsModel) GetMaxRetryCount(ctx context.Context) (int64, error) {
	var maxRetry int64
	query := fmt.Sprintf("SELECT MAX(retry_count) FROM %s", m.table)
	err := m.QueryRowNoCacheCtx(ctx, &maxRetry, query)
	if err != nil {
		return 0, fmt.Errorf("get max retry count failed: %w", err)
	}
	return maxRetry, nil
}
