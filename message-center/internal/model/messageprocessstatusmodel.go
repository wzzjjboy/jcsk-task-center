package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ MessageProcessStatusModel = (*customMessageProcessStatusModel)(nil)

type (
	// MessageProcessStatusModel is an interface to be customized, add more methods here,
	// and implement the added methods in customMessageProcessStatusModel.
	MessageProcessStatusModel interface {
		messageProcessStatusModel
		// 根据消息ID查找状态
		FindOneByMessageId(ctx context.Context, messageId string) (*MessageProcessStatus, error)
		// 更新消费者计数
		UpdateConsumerCounts(ctx context.Context, messageId string, successDelta, failedDelta, noRetryDelta, pendingDelta int64) error
		// 检查是否可以ACK
		CheckAckable(ctx context.Context, messageId string) (bool, error)
		// 标记为已ACK
		MarkAsAcked(ctx context.Context, messageId string) error
		// 统计未ACK的消息数量
		CountUnacked(ctx context.Context) (int64, error)
	}

	customMessageProcessStatusModel struct {
		*defaultMessageProcessStatusModel
	}
)

// NewMessageProcessStatusModel returns a model for the database table.
func NewMessageProcessStatusModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) MessageProcessStatusModel {
	return &customMessageProcessStatusModel{
		defaultMessageProcessStatusModel: newMessageProcessStatusModel(conn, c, opts...),
	}
}

// FindOneByMessageId 根据消息ID查找状态
func (m *customMessageProcessStatusModel) FindOneByMessageId(ctx context.Context, messageId string) (*MessageProcessStatus, error) {
	var resp MessageProcessStatus
	query := fmt.Sprintf("SELECT %s FROM %s WHERE message_id = ? LIMIT 1", messageProcessStatusRows, m.table)
	err := m.QueryRowNoCacheCtx(ctx, &resp, query, messageId)
	if err != nil {
		return nil, fmt.Errorf("query message process status by message_id failed: %w", err)
	}
	return &resp, nil
}

// UpdateConsumerCounts 更新消费者计数
func (m *customMessageProcessStatusModel) UpdateConsumerCounts(ctx context.Context, messageId string, successDelta, failedDelta, noRetryDelta, pendingDelta int64) error {
	query := fmt.Sprintf("UPDATE %s SET success_consumers = success_consumers + ?, failed_consumers = failed_consumers + ?, no_retry_consumers = no_retry_consumers + ?, pending_consumers = pending_consumers + ?, updated_at = NOW() WHERE message_id = ?", m.table)
	_, err := m.ExecNoCacheCtx(ctx, query, successDelta, failedDelta, noRetryDelta, pendingDelta, messageId)
	if err != nil {
		return fmt.Errorf("update consumer counts failed: %w", err)
	}
	return nil
}

// CheckAckable 检查是否可以ACK
func (m *customMessageProcessStatusModel) CheckAckable(ctx context.Context, messageId string) (bool, error) {
	var result struct {
		TotalConsumers   int64 `db:"total_consumers"`
		SuccessConsumers int64 `db:"success_consumers"`
		NoRetryConsumers int64 `db:"no_retry_consumers"`
		IsAcked          bool  `db:"is_acked"`
	}

	query := fmt.Sprintf("SELECT total_consumers, success_consumers, no_retry_consumers, is_acked FROM %s WHERE message_id = ? LIMIT 1", m.table)
	err := m.QueryRowNoCacheCtx(ctx, &result, query, messageId)
	if err != nil {
		return false, fmt.Errorf("query message process status failed: %w", err)
	}

	// 如果已经ACK过，返回false
	if result.IsAcked {
		return false, nil
	}

	// 检查是否所有消费者都已处理完成（成功或明确不重试）
	processedConsumers := result.SuccessConsumers + result.NoRetryConsumers
	return processedConsumers >= result.TotalConsumers, nil
}

// MarkAsAcked 标记为已ACK
func (m *customMessageProcessStatusModel) MarkAsAcked(ctx context.Context, messageId string) error {
	query := fmt.Sprintf("UPDATE %s SET is_acked = TRUE, acked_at = NOW(), updated_at = NOW() WHERE message_id = ?", m.table)
	_, err := m.ExecNoCacheCtx(ctx, query, messageId)
	if err != nil {
		return fmt.Errorf("mark as acked failed: %w", err)
	}
	return nil
}

// CountUnacked 统计未ACK的消息数量
func (m *customMessageProcessStatusModel) CountUnacked(ctx context.Context) (int64, error) {
	var count int64
	query := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE is_acked = FALSE", m.table)
	err := m.QueryRowNoCacheCtx(ctx, &count, query)
	if err != nil {
		return 0, fmt.Errorf("count unacked messages failed: %w", err)
	}
	return count, nil
}
