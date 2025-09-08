package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ TopicsModel = (*customTopicsModel)(nil)

type (
	// TopicsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customTopicsModel.
	TopicsModel interface {
		topicsModel
		// 分页查询Topics
		FindWithPagination(ctx context.Context, offset, limit int) ([]*Topics, int64, error)
		// 根据状态统计数量
		CountByStatus(ctx context.Context, status string) (int64, error)
	}

	customTopicsModel struct {
		*defaultTopicsModel
	}
)

// NewTopicsModel returns a model for the database table.
func NewTopicsModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) TopicsModel {
	return &customTopicsModel{
		defaultTopicsModel: newTopicsModel(conn, c, opts...),
	}
}

// FindWithPagination 分页查询Topics
func (m *customTopicsModel) FindWithPagination(ctx context.Context, offset, limit int) ([]*Topics, int64, error) {
	// 查询总数
	var total int64
	countSQL := "SELECT COUNT(*) FROM topics"
	err := m.QueryRowNoCacheCtx(ctx, &total, countSQL)
	if err != nil {
		return nil, 0, fmt.Errorf("query topics count failed: %w", err)
	}

	// 查询数据
	var topics []*Topics
	querySQL := "SELECT id, name, queue_driver, max_retry_count, retry_intervals, status, description, created_at, updated_at FROM topics ORDER BY created_at DESC LIMIT ? OFFSET ?"
	err = m.QueryRowsNoCacheCtx(ctx, &topics, querySQL, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("query topics failed: %w", err)
	}

	return topics, total, nil
}

// CountByStatus 根据状态统计数量
func (m *customTopicsModel) CountByStatus(ctx context.Context, status string) (int64, error) {
	var count int64
	countSQL := "SELECT COUNT(*) FROM topics WHERE status = ?"
	err := m.QueryRowNoCacheCtx(ctx, &count, countSQL, status)
	if err != nil {
		return 0, fmt.Errorf("count topics by status failed: %w", err)
	}
	return count, nil
}
