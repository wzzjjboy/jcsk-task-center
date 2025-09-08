package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"task-center/internal/model"

	"github.com/zeromicro/go-zero/core/logx"
)

// MetricRepository 指标仓储接口
type MetricRepository interface {
	// 任务指标相关
	CreateTaskMetric(ctx context.Context, metric *model.TaskMetric) error
	GetTaskMetrics(ctx context.Context, start, end time.Time) ([]*model.TaskMetric, error)
	DeleteOldTaskMetrics(ctx context.Context, cutoffTime time.Time, batchSize int) (int64, error)
	
	// 回调指标相关
	CreateCallbackMetric(ctx context.Context, metric *model.CallbackMetric) error
	GetCallbackMetrics(ctx context.Context, start, end time.Time) ([]*model.CallbackMetric, error)
	DeleteOldCallbackMetrics(ctx context.Context, cutoffTime time.Time, batchSize int) (int64, error)
	
	// 聚合指标查询
	GetTaskMetricsSummary(ctx context.Context, start, end time.Time) (*model.TaskMetricsSummary, error)
	GetCallbackMetricsSummary(ctx context.Context, start, end time.Time) (*model.CallbackMetricsSummary, error)
}

// metricRepositoryImpl 指标仓储实现
type metricRepositoryImpl struct {
	db *sql.DB
}

// NewMetricRepository 创建指标仓储
func NewMetricRepository(db *sql.DB) MetricRepository {
	return &metricRepositoryImpl{
		db: db,
	}
}

// CreateTaskMetric 创建任务指标
func (r *metricRepositoryImpl) CreateTaskMetric(ctx context.Context, metric *model.TaskMetric) error {
	query := `
		INSERT INTO task_metrics (
			id, task_id, business_id, metric_type, metric_name, metric_value,
			labels, timestamp, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	
	_, err := r.db.ExecContext(ctx, query,
		metric.ID, metric.TaskID, metric.BusinessID, metric.MetricType,
		metric.MetricName, metric.MetricValue, metric.Labels,
		metric.Timestamp, metric.CreatedAt,
	)
	
	if err != nil {
		return fmt.Errorf("failed to create task metric: %w", err)
	}
	
	return nil
}

// GetTaskMetrics 获取任务指标
func (r *metricRepositoryImpl) GetTaskMetrics(ctx context.Context, start, end time.Time) ([]*model.TaskMetric, error) {
	query := `
		SELECT id, task_id, business_id, metric_type, metric_name, metric_value,
			   labels, timestamp, created_at
		FROM task_metrics
		WHERE timestamp BETWEEN ? AND ?
		ORDER BY timestamp DESC
	`
	
	rows, err := r.db.QueryContext(ctx, query, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to query task metrics: %w", err)
	}
	defer rows.Close()
	
	var metrics []*model.TaskMetric
	for rows.Next() {
		var metric model.TaskMetric
		err := rows.Scan(
			&metric.ID, &metric.TaskID, &metric.BusinessID, &metric.MetricType,
			&metric.MetricName, &metric.MetricValue, &metric.Labels,
			&metric.Timestamp, &metric.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan task metric: %w", err)
		}
		metrics = append(metrics, &metric)
	}
	
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating task metric rows: %w", err)
	}
	
	return metrics, nil
}

// DeleteOldTaskMetrics 删除旧的任务指标
func (r *metricRepositoryImpl) DeleteOldTaskMetrics(ctx context.Context, cutoffTime time.Time, batchSize int) (int64, error) {
	var totalDeleted int64
	
	for {
		query := `
			DELETE FROM task_metrics 
			WHERE timestamp < ? 
			LIMIT ?
		`
		
		result, err := r.db.ExecContext(ctx, query, cutoffTime, batchSize)
		if err != nil {
			return totalDeleted, fmt.Errorf("failed to delete old task metrics: %w", err)
		}
		
		affected, err := result.RowsAffected()
		if err != nil {
			return totalDeleted, fmt.Errorf("failed to get affected rows: %w", err)
		}
		
		totalDeleted += affected
		
		if affected < int64(batchSize) {
			break
		}
		
		time.Sleep(100 * time.Millisecond)
	}
	
	logx.Infof("Deleted %d old task metrics before %v", totalDeleted, cutoffTime)
	return totalDeleted, nil
}

// CreateCallbackMetric 创建回调指标
func (r *metricRepositoryImpl) CreateCallbackMetric(ctx context.Context, metric *model.CallbackMetric) error {
	query := `
		INSERT INTO callback_metrics (
			id, task_id, business_id, metric_type, metric_name, metric_value,
			labels, timestamp, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	
	_, err := r.db.ExecContext(ctx, query,
		metric.ID, metric.TaskID, metric.BusinessID, metric.MetricType,
		metric.MetricName, metric.MetricValue, metric.Labels,
		metric.Timestamp, metric.CreatedAt,
	)
	
	if err != nil {
		return fmt.Errorf("failed to create callback metric: %w", err)
	}
	
	return nil
}

// GetCallbackMetrics 获取回调指标
func (r *metricRepositoryImpl) GetCallbackMetrics(ctx context.Context, start, end time.Time) ([]*model.CallbackMetric, error) {
	query := `
		SELECT id, task_id, business_id, metric_type, metric_name, metric_value,
			   labels, timestamp, created_at
		FROM callback_metrics
		WHERE timestamp BETWEEN ? AND ?
		ORDER BY timestamp DESC
	`
	
	rows, err := r.db.QueryContext(ctx, query, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to query callback metrics: %w", err)
	}
	defer rows.Close()
	
	var metrics []*model.CallbackMetric
	for rows.Next() {
		var metric model.CallbackMetric
		err := rows.Scan(
			&metric.ID, &metric.TaskID, &metric.BusinessID, &metric.MetricType,
			&metric.MetricName, &metric.MetricValue, &metric.Labels,
			&metric.Timestamp, &metric.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan callback metric: %w", err)
		}
		metrics = append(metrics, &metric)
	}
	
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating callback metric rows: %w", err)
	}
	
	return metrics, nil
}

// DeleteOldCallbackMetrics 删除旧的回调指标
func (r *metricRepositoryImpl) DeleteOldCallbackMetrics(ctx context.Context, cutoffTime time.Time, batchSize int) (int64, error) {
	var totalDeleted int64
	
	for {
		query := `
			DELETE FROM callback_metrics 
			WHERE timestamp < ? 
			LIMIT ?
		`
		
		result, err := r.db.ExecContext(ctx, query, cutoffTime, batchSize)
		if err != nil {
			return totalDeleted, fmt.Errorf("failed to delete old callback metrics: %w", err)
		}
		
		affected, err := result.RowsAffected()
		if err != nil {
			return totalDeleted, fmt.Errorf("failed to get affected rows: %w", err)
		}
		
		totalDeleted += affected
		
		if affected < int64(batchSize) {
			break
		}
		
		time.Sleep(100 * time.Millisecond)
	}
	
	logx.Infof("Deleted %d old callback metrics before %v", totalDeleted, cutoffTime)
	return totalDeleted, nil
}

// GetTaskMetricsSummary 获取任务指标汇总
func (r *metricRepositoryImpl) GetTaskMetricsSummary(ctx context.Context, start, end time.Time) (*model.TaskMetricsSummary, error) {
	query := `
		SELECT 
			COUNT(*) as total_count,
			AVG(CASE WHEN metric_name = 'task_duration' THEN metric_value END) as avg_duration,
			MAX(CASE WHEN metric_name = 'task_duration' THEN metric_value END) as max_duration,
			MIN(CASE WHEN metric_name = 'task_duration' THEN metric_value END) as min_duration
		FROM task_metrics
		WHERE timestamp BETWEEN ? AND ?
	`
	
	var summary model.TaskMetricsSummary
	err := r.db.QueryRowContext(ctx, query, start, end).Scan(
		&summary.TotalCount, &summary.AvgDuration, &summary.MaxDuration, &summary.MinDuration,
	)
	
	if err != nil {
		return nil, fmt.Errorf("failed to get task metrics summary: %w", err)
	}
	
	return &summary, nil
}

// GetCallbackMetricsSummary 获取回调指标汇总
func (r *metricRepositoryImpl) GetCallbackMetricsSummary(ctx context.Context, start, end time.Time) (*model.CallbackMetricsSummary, error) {
	query := `
		SELECT 
			COUNT(*) as total_count,
			AVG(CASE WHEN metric_name = 'callback_duration' THEN metric_value END) as avg_duration,
			MAX(CASE WHEN metric_name = 'callback_duration' THEN metric_value END) as max_duration,
			MIN(CASE WHEN metric_name = 'callback_duration' THEN metric_value END) as min_duration,
			SUM(CASE WHEN metric_name = 'callback_success' AND metric_value = 1 THEN 1 ELSE 0 END) as success_count,
			SUM(CASE WHEN metric_name = 'callback_failure' AND metric_value = 1 THEN 1 ELSE 0 END) as failure_count
		FROM callback_metrics
		WHERE timestamp BETWEEN ? AND ?
	`
	
	var summary model.CallbackMetricsSummary
	err := r.db.QueryRowContext(ctx, query, start, end).Scan(
		&summary.TotalCount, &summary.AvgDuration, &summary.MaxDuration, &summary.MinDuration,
		&summary.SuccessCount, &summary.FailureCount,
	)
	
	if err != nil {
		return nil, fmt.Errorf("failed to get callback metrics summary: %w", err)
	}
	
	return &summary, nil
}
