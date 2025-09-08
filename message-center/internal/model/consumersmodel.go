package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ ConsumersModel = (*customConsumersModel)(nil)

type (
	// ConsumersModel is an interface to be customized, add more methods here,
	// and implement the added methods in customConsumersModel.
	ConsumersModel interface {
		consumersModel
		// 根据TopicID查询消费者
		FindByTopicId(ctx context.Context, topicId string) ([]*Consumers, error)
		// 分页查询消费者
		FindWithPagination(ctx context.Context, offset, limit int) ([]*Consumers, int64, error)
		// 根据TopicID分页查询消费者
		FindByTopicIdWithPagination(ctx context.Context, topicId string, offset, limit int) ([]*Consumers, int64, error)
		// 根据状态统计数量
		CountByStatus(ctx context.Context, status string) (int64, error)
	}

	customConsumersModel struct {
		*defaultConsumersModel
	}
)

// NewConsumersModel returns a model for the database table.
func NewConsumersModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) ConsumersModel {
	return &customConsumersModel{
		defaultConsumersModel: newConsumersModel(conn, c, opts...),
	}
}

// FindByTopicId 根据TopicID查询消费者
func (m *customConsumersModel) FindByTopicId(ctx context.Context, topicId string) ([]*Consumers, error) {
	var consumers []*Consumers
	query := "SELECT id, topic_id, name, callback_url, headers, timeout, status, description, created_at, updated_at FROM consumers WHERE topic_id = ?"
	err := m.QueryRowsNoCacheCtx(ctx, &consumers, query, topicId)
	if err != nil {
		return nil, fmt.Errorf("query consumers by topic_id failed: %w", err)
	}
	return consumers, nil
}

// FindWithPagination 分页查询消费者
func (m *customConsumersModel) FindWithPagination(ctx context.Context, offset, limit int) ([]*Consumers, int64, error) {
	// 查询总数
	var total int64
	countSQL := "SELECT COUNT(*) FROM consumers"
	err := m.QueryRowNoCacheCtx(ctx, &total, countSQL)
	if err != nil {
		return nil, 0, fmt.Errorf("query consumers count failed: %w", err)
	}

	// 查询数据
	var consumers []*Consumers
	querySQL := "SELECT id, topic_id, name, callback_url, headers, timeout, status, description, created_at, updated_at FROM consumers ORDER BY created_at DESC LIMIT ? OFFSET ?"
	err = m.QueryRowsNoCacheCtx(ctx, &consumers, querySQL, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("query consumers failed: %w", err)
	}

	return consumers, total, nil
}

// FindByTopicIdWithPagination 根据TopicID分页查询消费者
func (m *customConsumersModel) FindByTopicIdWithPagination(ctx context.Context, topicId string, offset, limit int) ([]*Consumers, int64, error) {
	// 查询总数
	var total int64
	countSQL := "SELECT COUNT(*) FROM consumers WHERE topic_id = ?"
	err := m.QueryRowNoCacheCtx(ctx, &total, countSQL, topicId)
	if err != nil {
		return nil, 0, fmt.Errorf("query consumers count by topic_id failed: %w", err)
	}

	// 查询数据
	var consumers []*Consumers
	querySQL := "SELECT id, topic_id, name, callback_url, headers, timeout, status, description, created_at, updated_at FROM consumers WHERE topic_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?"
	err = m.QueryRowsNoCacheCtx(ctx, &consumers, querySQL, topicId, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("query consumers by topic_id failed: %w", err)
	}

	return consumers, total, nil
}

// CountByStatus 根据状态统计数量
func (m *customConsumersModel) CountByStatus(ctx context.Context, status string) (int64, error) {
	var count int64
	countSQL := "SELECT COUNT(*) FROM consumers WHERE status = ?"
	err := m.QueryRowNoCacheCtx(ctx, &count, countSQL, status)
	if err != nil {
		return 0, fmt.Errorf("count consumers by status failed: %w", err)
	}
	return count, nil
}
