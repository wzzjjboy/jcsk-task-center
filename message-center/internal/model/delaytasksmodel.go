package model

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ DelayTasksModel = (*customDelayTasksModel)(nil)

type (
	// DelayTasksModel is an interface to be customized, add more methods here,
	// and implement the added methods in customDelayTasksModel.
	DelayTasksModel interface {
		delayTasksModel
		// 根据外部任务ID查找延时任务
		FindOneByExternalTaskId(ctx context.Context, externalTaskId string) (*DelayTasks, error)
		// 根据条件查找延时任务列表
		FindWithConditions(ctx context.Context, conditions map[string]interface{}, offset, limit int) ([]*DelayTasks, int64, error)
		// 删除过期任务
		DeleteExpiredTasks(ctx context.Context, cutoffTime time.Time, batchSize int) (int64, error)
		// 根据消息ID和消费者ID查找任务
		FindByMessageAndConsumer(ctx context.Context, messageId, consumerId string) ([]*DelayTasks, error)
		// 按状态统计数量
		CountByStatus(ctx context.Context, status string) (int64, error)
		// 按状态统计指定时间之后的数量
		CountByStatusSince(ctx context.Context, status string, since time.Time) (int64, error)
		// 获取平均重试间隔
		GetAverageRetryInterval(ctx context.Context) (float64, error)
	}

	customDelayTasksModel struct {
		*defaultDelayTasksModel
	}
)

// NewDelayTasksModel returns a model for the database table.
func NewDelayTasksModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) DelayTasksModel {
	return &customDelayTasksModel{
		defaultDelayTasksModel: newDelayTasksModel(conn, c, opts...),
	}
}

// FindOneByExternalTaskId 根据外部任务ID查找延时任务
func (m *customDelayTasksModel) FindOneByExternalTaskId(ctx context.Context, externalTaskId string) (*DelayTasks, error) {
	var resp DelayTasks
	query := fmt.Sprintf("SELECT %s FROM %s WHERE external_task_id = ? LIMIT 1", delayTasksRows, m.table)
	err := m.QueryRowNoCacheCtx(ctx, &resp, query, externalTaskId)
	if err != nil {
		return nil, fmt.Errorf("query delay task by external_task_id failed: %w", err)
	}
	return &resp, nil
}

// FindWithConditions 根据条件查找延时任务列表
func (m *customDelayTasksModel) FindWithConditions(ctx context.Context, conditions map[string]interface{}, offset, limit int) ([]*DelayTasks, int64, error) {
	var whereClauses []string
	var args []interface{}

	// 构建WHERE条件
	for key, value := range conditions {
		whereClauses = append(whereClauses, fmt.Sprintf("%s = ?", key))
		args = append(args, value)
	}

	whereClause := ""
	if len(whereClauses) > 0 {
		whereClause = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	// 查询总数
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s %s", m.table, whereClause)
	var total int64
	err := m.QueryRowNoCacheCtx(ctx, &total, countQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("query delay tasks count failed: %w", err)
	}

	// 查询数据
	dataQuery := fmt.Sprintf("SELECT %s FROM %s %s ORDER BY created_at DESC LIMIT ? OFFSET ?", delayTasksRows, m.table, whereClause)
	args = append(args, limit, offset)

	var resp []*DelayTasks
	err = m.QueryRowsNoCacheCtx(ctx, &resp, dataQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("query delay tasks failed: %w", err)
	}

	return resp, total, nil
}

// DeleteExpiredTasks 删除过期任务
func (m *customDelayTasksModel) DeleteExpiredTasks(ctx context.Context, cutoffTime time.Time, batchSize int) (int64, error) {
	query := fmt.Sprintf("DELETE FROM %s WHERE created_at < ? AND status IN ('executed', 'cancelled') LIMIT ?", m.table)
	result, err := m.ExecNoCacheCtx(ctx, query, cutoffTime, batchSize)
	if err != nil {
		return 0, fmt.Errorf("delete expired delay tasks failed: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("get affected rows failed: %w", err)
	}

	return affected, nil
}

// FindByMessageAndConsumer 根据消息ID和消费者ID查找任务
func (m *customDelayTasksModel) FindByMessageAndConsumer(ctx context.Context, messageId, consumerId string) ([]*DelayTasks, error) {
	var resp []*DelayTasks
	query := fmt.Sprintf("SELECT %s FROM %s WHERE message_id = ? AND consumer_id = ? ORDER BY created_at DESC", delayTasksRows, m.table)
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, messageId, consumerId)
	if err != nil {
		return nil, fmt.Errorf("query delay tasks by message and consumer failed: %w", err)
	}
	return resp, nil
}

// CountByStatus 按状态统计数量
func (m *customDelayTasksModel) CountByStatus(ctx context.Context, status string) (int64, error) {
	var count int64
	query := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE status = ?", m.table)
	err := m.QueryRowNoCacheCtx(ctx, &count, query, status)
	if err != nil {
		return 0, fmt.Errorf("count delay tasks by status failed: %w", err)
	}
	return count, nil
}

// CountByStatusSince 按状态统计指定时间之后的数量
func (m *customDelayTasksModel) CountByStatusSince(ctx context.Context, status string, since time.Time) (int64, error) {
	var count int64
	query := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE status = ? AND created_at >= ?", m.table)
	err := m.QueryRowNoCacheCtx(ctx, &count, query, status, since)
	if err != nil {
		return 0, fmt.Errorf("count delay tasks by status since failed: %w", err)
	}
	return count, nil
}

// GetAverageRetryInterval 获取平均重试间隔（秒）
func (m *customDelayTasksModel) GetAverageRetryInterval(ctx context.Context) (float64, error) {
	var avgInterval float64
	query := fmt.Sprintf("SELECT AVG(TIMESTAMPDIFF(SECOND, created_at, scheduled_at)) FROM %s WHERE retry_count > 0", m.table)
	err := m.QueryRowNoCacheCtx(ctx, &avgInterval, query)
	if err != nil {
		return 0, fmt.Errorf("get average retry interval failed: %w", err)
	}
	return avgInterval, nil
}
