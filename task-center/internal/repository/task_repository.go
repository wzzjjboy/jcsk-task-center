package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"task-center/internal/model"

	"github.com/zeromicro/go-zero/core/logx"
)

// TaskRepository 任务仓储接口
type TaskRepository interface {
	Create(ctx context.Context, task *model.Task) error
	GetByID(ctx context.Context, id string) (*model.Task, error)
	Update(ctx context.Context, task *model.Task) error
	Delete(ctx context.Context, id string) error
	ListPendingTasks(ctx context.Context) ([]*model.Task, error)
	ListByStatus(ctx context.Context, status model.TaskStatus, limit int) ([]*model.Task, error)
	ListWithFilter(ctx context.Context, filter *TaskFilter) ([]*model.Task, int64, error)
	UpdateStatus(ctx context.Context, id string, status model.TaskStatus) error
	GetTaskStats(ctx context.Context) (*model.TaskStats, error)
	GetTaskStatsByTimeRange(ctx context.Context, start, end time.Time) (*model.TaskStats, error)
	// 数据清理相关方法
	DeleteOldTasks(ctx context.Context, status model.TaskStatus, cutoffTime time.Time, batchSize int) (int64, error)
}

// TaskFilter 任务过滤条件
type TaskFilter struct {
	Status     *model.TaskStatus `json:"status,omitempty"`
	BusinessID *string           `json:"business_id,omitempty"`
	StartTime  *time.Time        `json:"start_time,omitempty"`
	EndTime    *time.Time        `json:"end_time,omitempty"`
	Page       int               `json:"page"`
	Size       int               `json:"size"`
}

// taskRepositoryImpl 任务仓储实现
type taskRepositoryImpl struct {
	db *sql.DB
}

// NewTaskRepository 创建任务仓储
func NewTaskRepository(db *sql.DB) TaskRepository {
	return &taskRepositoryImpl{
		db: db,
	}
}

// Create 创建任务
func (r *taskRepositoryImpl) Create(ctx context.Context, task *model.Task) error {
	query := `
		INSERT INTO tasks (
			id, asynq_task_id, callback_url, http_method, request_headers, payload,
			retry_intervals, max_retries, current_retry, status, execute_at, 
			next_execute_at, timeout, description, business_id, priority
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	// 序列化JSON字段
	requestHeaders, err := json.Marshal(task.RequestHeaders)
	if err != nil {
		return fmt.Errorf("failed to marshal request headers: %w", err)
	}

	retryIntervals, err := json.Marshal(task.RetryIntervals.ToStringSlice())
	if err != nil {
		return fmt.Errorf("failed to marshal retry intervals: %w", err)
	}

	_, err = r.db.ExecContext(ctx, query,
		task.ID, task.AsynqTaskID, task.CallbackURL, task.HTTPMethod,
		requestHeaders, task.Payload, retryIntervals, task.MaxRetries,
		task.CurrentRetry, task.Status, task.ExecuteAt, task.NextExecuteAt,
		task.Timeout, task.Description, task.BusinessID, task.Priority,
	)

	if err != nil {
		return fmt.Errorf("failed to create task: %w", err)
	}

	logx.Infof("Task created successfully: %s", task.ID)
	return nil
}

// GetByID 根据ID获取任务
func (r *taskRepositoryImpl) GetByID(ctx context.Context, id string) (*model.Task, error) {
	query := `
		SELECT id, asynq_task_id, callback_url, http_method, request_headers, payload,
			   retry_intervals, max_retries, current_retry, status, execute_at,
			   next_execute_at, timeout, description, business_id, priority,
			   created_at, updated_at, completed_at
		FROM tasks WHERE id = ?
	`

	row := r.db.QueryRowContext(ctx, query, id)
	task, err := r.scanTask(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("task not found: %s", id)
		}
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	return task, nil
}

// Update 更新任务
func (r *taskRepositoryImpl) Update(ctx context.Context, task *model.Task) error {
	query := `
		UPDATE tasks SET
			asynq_task_id = ?, callback_url = ?, http_method = ?, request_headers = ?,
			payload = ?, retry_intervals = ?, max_retries = ?, current_retry = ?,
			status = ?, execute_at = ?, next_execute_at = ?, timeout = ?,
			description = ?, business_id = ?, priority = ?, updated_at = CURRENT_TIMESTAMP,
			completed_at = CASE WHEN ? IN ('completed', 'failed', 'cancelled') THEN CURRENT_TIMESTAMP ELSE completed_at END
		WHERE id = ?
	`

	// 序列化JSON字段
	requestHeaders, err := json.Marshal(task.RequestHeaders)
	if err != nil {
		return fmt.Errorf("failed to marshal request headers: %w", err)
	}

	retryIntervals, err := json.Marshal(task.RetryIntervals.ToStringSlice())
	if err != nil {
		return fmt.Errorf("failed to marshal retry intervals: %w", err)
	}

	result, err := r.db.ExecContext(ctx, query,
		task.AsynqTaskID, task.CallbackURL, task.HTTPMethod, requestHeaders,
		task.Payload, retryIntervals, task.MaxRetries, task.CurrentRetry,
		task.Status, task.ExecuteAt, task.NextExecuteAt, task.Timeout,
		task.Description, task.BusinessID, task.Priority, task.Status, task.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("task not found: %s", task.ID)
	}

	logx.Infof("Task updated successfully: %s", task.ID)
	return nil
}

// Delete 删除任务
func (r *taskRepositoryImpl) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM tasks WHERE id = ?`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("task not found: %s", id)
	}

	logx.Infof("Task deleted successfully: %s", id)
	return nil
}

// ListPendingTasks 获取待执行任务列表
func (r *taskRepositoryImpl) ListPendingTasks(ctx context.Context) ([]*model.Task, error) {
	query := `
		SELECT id, asynq_task_id, callback_url, http_method, request_headers, payload,
			   retry_intervals, max_retries, current_retry, status, execute_at,
			   next_execute_at, timeout, description, business_id, priority,
			   created_at, updated_at, completed_at
		FROM tasks 
		WHERE status = 'pending' 
		  AND (execute_at IS NULL OR execute_at <= CURRENT_TIMESTAMP)
		ORDER BY priority DESC, created_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list pending tasks: %w", err)
	}
	defer rows.Close()

	return r.scanTasks(rows)
}

// ListByStatus 根据状态获取任务列表
func (r *taskRepositoryImpl) ListByStatus(ctx context.Context, status model.TaskStatus, limit int) ([]*model.Task, error) {
	query := `
		SELECT id, asynq_task_id, callback_url, http_method, request_headers, payload,
			   retry_intervals, max_retries, current_retry, status, execute_at,
			   next_execute_at, timeout, description, business_id, priority,
			   created_at, updated_at, completed_at
		FROM tasks 
		WHERE status = ?
		ORDER BY created_at DESC
		LIMIT ?
	`

	rows, err := r.db.QueryContext(ctx, query, status, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list tasks by status: %w", err)
	}
	defer rows.Close()

	return r.scanTasks(rows)
}

// ListWithFilter 根据过滤条件获取任务列表
func (r *taskRepositoryImpl) ListWithFilter(ctx context.Context, filter *TaskFilter) ([]*model.Task, int64, error) {
	// 构建查询条件
	whereClause := "WHERE 1=1"
	args := []interface{}{}

	if filter.Status != nil {
		whereClause += " AND status = ?"
		args = append(args, *filter.Status)
	}

	if filter.BusinessID != nil {
		whereClause += " AND business_id = ?"
		args = append(args, *filter.BusinessID)
	}

	if filter.StartTime != nil {
		whereClause += " AND created_at >= ?"
		args = append(args, *filter.StartTime)
	}

	if filter.EndTime != nil {
		whereClause += " AND created_at <= ?"
		args = append(args, *filter.EndTime)
	}

	// 获取总数
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM tasks %s", whereClause)
	var total int64
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count tasks: %w", err)
	}

	// 获取分页数据
	offset := (filter.Page - 1) * filter.Size
	dataQuery := fmt.Sprintf(`
		SELECT id, asynq_task_id, callback_url, http_method, request_headers, payload,
			   retry_intervals, max_retries, current_retry, status, execute_at,
			   next_execute_at, timeout, description, business_id, priority,
			   created_at, updated_at, completed_at
		FROM tasks %s
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, whereClause)

	args = append(args, filter.Size, offset)
	rows, err := r.db.QueryContext(ctx, dataQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list tasks with filter: %w", err)
	}
	defer rows.Close()

	tasks, err := r.scanTasks(rows)
	if err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
}

// UpdateStatus 更新任务状态
func (r *taskRepositoryImpl) UpdateStatus(ctx context.Context, id string, status model.TaskStatus) error {
	query := `
		UPDATE tasks SET
			status = ?,
			updated_at = CURRENT_TIMESTAMP,
			completed_at = CASE WHEN ? IN ('completed', 'failed', 'cancelled') THEN CURRENT_TIMESTAMP ELSE completed_at END
		WHERE id = ?
	`

	result, err := r.db.ExecContext(ctx, query, status, status, id)
	if err != nil {
		return fmt.Errorf("failed to update task status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("task not found: %s", id)
	}

	logx.Infof("Task status updated: %s -> %s", id, status)
	return nil
}

// GetTaskStats 获取任务统计信息
func (r *taskRepositoryImpl) GetTaskStats(ctx context.Context) (*model.TaskStats, error) {
	query := `
		SELECT
			COUNT(*) as total,
			SUM(CASE WHEN status = 'pending' THEN 1 ELSE 0 END) as pending,
			SUM(CASE WHEN status = 'running' THEN 1 ELSE 0 END) as running,
			SUM(CASE WHEN status = 'completed' THEN 1 ELSE 0 END) as completed,
			SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END) as failed,
			SUM(CASE WHEN status = 'cancelled' THEN 1 ELSE 0 END) as cancelled
		FROM tasks
	`

	var stats model.TaskStats
	err := r.db.QueryRowContext(ctx, query).Scan(
		&stats.Total, &stats.Pending, &stats.Running,
		&stats.Completed, &stats.Failed, &stats.Cancelled,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get task stats: %w", err)
	}

	return &stats, nil
}

// GetTaskStatsByTimeRange 根据时间范围获取任务统计信息
func (r *taskRepositoryImpl) GetTaskStatsByTimeRange(ctx context.Context, start, end time.Time) (*model.TaskStats, error) {
	query := `
		SELECT
			COUNT(*) as total,
			SUM(CASE WHEN status = 'pending' THEN 1 ELSE 0 END) as pending,
			SUM(CASE WHEN status = 'running' THEN 1 ELSE 0 END) as running,
			SUM(CASE WHEN status = 'completed' THEN 1 ELSE 0 END) as completed,
			SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END) as failed,
			SUM(CASE WHEN status = 'cancelled' THEN 1 ELSE 0 END) as cancelled
		FROM tasks
		WHERE created_at BETWEEN ? AND ?
	`

	var stats model.TaskStats
	err := r.db.QueryRowContext(ctx, query, start, end).Scan(
		&stats.Total, &stats.Pending, &stats.Running,
		&stats.Completed, &stats.Failed, &stats.Cancelled,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get task stats by time range: %w", err)
	}

	return &stats, nil
}

// scanTask 扫描单个任务
func (r *taskRepositoryImpl) scanTask(row *sql.Row) (*model.Task, error) {
	var task model.Task
	var requestHeaders, retryIntervals []byte
	var executeAt, nextExecuteAt, completedAt sql.NullTime

	err := row.Scan(
		&task.ID, &task.AsynqTaskID, &task.CallbackURL, &task.HTTPMethod,
		&requestHeaders, &task.Payload, &retryIntervals, &task.MaxRetries,
		&task.CurrentRetry, &task.Status, &executeAt, &nextExecuteAt,
		&task.Timeout, &task.Description, &task.BusinessID, &task.Priority,
		&task.CreatedAt, &task.UpdatedAt, &completedAt,
	)
	if err != nil {
		return nil, err
	}

	// 反序列化JSON字段
	if len(requestHeaders) > 0 {
		if err := json.Unmarshal(requestHeaders, &task.RequestHeaders); err != nil {
			return nil, fmt.Errorf("failed to unmarshal request headers: %w", err)
		}
	}

	if len(retryIntervals) > 0 {
		var intervals []string
		if err := json.Unmarshal(retryIntervals, &intervals); err != nil {
			return nil, fmt.Errorf("failed to unmarshal retry intervals: %w", err)
		}
		if err := task.RetryIntervals.FromStringSlice(intervals); err != nil {
			return nil, fmt.Errorf("failed to parse retry intervals: %w", err)
		}
	}

	// 处理可空时间字段
	if executeAt.Valid {
		task.ExecuteAt = &executeAt.Time
	}
	if nextExecuteAt.Valid {
		task.NextExecuteAt = &nextExecuteAt.Time
	}
	if completedAt.Valid {
		task.CompletedAt = &completedAt.Time
	}

	return &task, nil
}

// scanTasks 扫描多个任务
func (r *taskRepositoryImpl) scanTasks(rows *sql.Rows) ([]*model.Task, error) {
	var tasks []*model.Task

	for rows.Next() {
		var task model.Task
		var requestHeaders, retryIntervals []byte
		var executeAt, nextExecuteAt, completedAt sql.NullTime

		err := rows.Scan(
			&task.ID, &task.AsynqTaskID, &task.CallbackURL, &task.HTTPMethod,
			&requestHeaders, &task.Payload, &retryIntervals, &task.MaxRetries,
			&task.CurrentRetry, &task.Status, &executeAt, &nextExecuteAt,
			&task.Timeout, &task.Description, &task.BusinessID, &task.Priority,
			&task.CreatedAt, &task.UpdatedAt, &completedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan task: %w", err)
		}

		// 反序列化JSON字段
		if len(requestHeaders) > 0 {
			if err := json.Unmarshal(requestHeaders, &task.RequestHeaders); err != nil {
				return nil, fmt.Errorf("failed to unmarshal request headers: %w", err)
			}
		}

		if len(retryIntervals) > 0 {
			var intervals []string
			if err := json.Unmarshal(retryIntervals, &intervals); err != nil {
				return nil, fmt.Errorf("failed to unmarshal retry intervals: %w", err)
			}
			if err := task.RetryIntervals.FromStringSlice(intervals); err != nil {
				return nil, fmt.Errorf("failed to parse retry intervals: %w", err)
			}
		}

		// 处理可空时间字段
		if executeAt.Valid {
			task.ExecuteAt = &executeAt.Time
		}
		if nextExecuteAt.Valid {
			task.NextExecuteAt = &nextExecuteAt.Time
		}
		if completedAt.Valid {
			task.CompletedAt = &completedAt.Time
		}

		tasks = append(tasks, &task)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return tasks, nil
}

// DeleteOldTasks 删除旧任务
func (r *taskRepositoryImpl) DeleteOldTasks(ctx context.Context, status model.TaskStatus, cutoffTime time.Time, batchSize int) (int64, error) {
	var totalDeleted int64

	for {
		// 分批删除，避免长时间锁表
		query := `
			DELETE FROM tasks
			WHERE status = ? AND updated_at < ?
			LIMIT ?
		`

		result, err := r.db.ExecContext(ctx, query, status, cutoffTime, batchSize)
		if err != nil {
			return totalDeleted, fmt.Errorf("failed to delete old tasks: %w", err)
		}

		affected, err := result.RowsAffected()
		if err != nil {
			return totalDeleted, fmt.Errorf("failed to get affected rows: %w", err)
		}

		totalDeleted += affected

		// 如果删除的行数小于批次大小，说明已经删除完毕
		if affected < int64(batchSize) {
			break
		}

		// 短暂休息，避免对数据库造成过大压力
		time.Sleep(100 * time.Millisecond)
	}

	logx.Infof("Deleted %d old tasks with status %s before %v", totalDeleted, status, cutoffTime)
	return totalDeleted, nil
}
