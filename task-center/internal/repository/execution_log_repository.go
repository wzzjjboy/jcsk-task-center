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

// ExecutionLogRepository 执行日志仓储接口
type ExecutionLogRepository interface {
	Create(ctx context.Context, log *model.ExecutionLog) error
	GetByID(ctx context.Context, id string) (*model.ExecutionLog, error)
	GetByTaskID(ctx context.Context, taskID string, limit, offset int) ([]*model.ExecutionLog, error)
	GetLatestByTaskID(ctx context.Context, taskID string) (*model.ExecutionLog, error)
	GetCallbackStatsByTimeRange(ctx context.Context, start, end time.Time) (*model.CallbackStats, error)
	GetCallbackDurations(ctx context.Context, start, end time.Time) ([]float64, error)
	GetAverageExecutionDuration(ctx context.Context, start, end time.Time) (float64, error)
	DeleteByTaskID(ctx context.Context, taskID string) error
	DeleteOlderThan(ctx context.Context, before time.Time, limit int) (int64, error)
	// 数据清理相关方法
	DeleteOldLogs(ctx context.Context, cutoffTime time.Time, batchSize int) (int64, error)
}

// executionLogRepositoryImpl 执行日志仓储实现
type executionLogRepositoryImpl struct {
	db *sql.DB
}

// NewExecutionLogRepository 创建执行日志仓储
func NewExecutionLogRepository(db *sql.DB) ExecutionLogRepository {
	return &executionLogRepositoryImpl{
		db: db,
	}
}

// Create 创建执行日志
func (r *executionLogRepositoryImpl) Create(ctx context.Context, log *model.ExecutionLog) error {
	query := `
		INSERT INTO execution_logs (
			id, task_id, execute_time, attempt_number, request_url, request_method,
			request_headers, request_body, response_code, response_headers, response_body,
			duration, is_success, should_retry, error_message, error_type, error_code,
			remote_addr, dns_lookup_time, tcp_connect_time, tls_handshake_time
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	// 序列化JSON字段
	requestHeaders, err := json.Marshal(log.RequestHeaders)
	if err != nil {
		return fmt.Errorf("failed to marshal request headers: %w", err)
	}

	responseHeaders, err := json.Marshal(log.ResponseHeaders)
	if err != nil {
		return fmt.Errorf("failed to marshal response headers: %w", err)
	}

	_, err = r.db.ExecContext(ctx, query,
		log.ID, log.TaskID, log.ExecuteTime, log.AttemptNumber,
		log.RequestURL, log.RequestMethod, requestHeaders, log.RequestBody,
		log.ResponseCode, responseHeaders, log.ResponseBody, log.Duration,
		log.IsSuccess, log.ShouldRetry, log.ErrorMessage, log.ErrorType,
		log.ErrorCode, log.RemoteAddr, log.DNSLookupTime, log.TCPConnectTime,
		log.TLSHandshakeTime,
	)

	if err != nil {
		return fmt.Errorf("failed to create execution log: %w", err)
	}

	logx.Infof("Execution log created successfully: %s", log.ID)
	return nil
}

// GetByID 根据ID获取执行日志
func (r *executionLogRepositoryImpl) GetByID(ctx context.Context, id string) (*model.ExecutionLog, error) {
	query := `
		SELECT id, task_id, execute_time, attempt_number, request_url, request_method,
			   request_headers, request_body, response_code, response_headers, response_body,
			   duration, is_success, should_retry, error_message, error_type, error_code,
			   remote_addr, dns_lookup_time, tcp_connect_time, tls_handshake_time, created_at
		FROM execution_logs WHERE id = ?
	`

	row := r.db.QueryRowContext(ctx, query, id)
	log, err := r.scanExecutionLog(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("execution log not found: %s", id)
		}
		return nil, fmt.Errorf("failed to get execution log: %w", err)
	}

	return log, nil
}

// GetByTaskID 根据任务ID获取执行日志列表
func (r *executionLogRepositoryImpl) GetByTaskID(ctx context.Context, taskID string, limit, offset int) ([]*model.ExecutionLog, error) {
	query := `
		SELECT id, task_id, execute_time, attempt_number, request_url, request_method,
			   request_headers, request_body, response_code, response_headers, response_body,
			   duration, is_success, should_retry, error_message, error_type, error_code,
			   remote_addr, dns_lookup_time, tcp_connect_time, tls_handshake_time, created_at
		FROM execution_logs 
		WHERE task_id = ?
		ORDER BY execute_time DESC
		LIMIT ? OFFSET ?
	`

	rows, err := r.db.QueryContext(ctx, query, taskID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get execution logs by task ID: %w", err)
	}
	defer rows.Close()

	return r.scanExecutionLogs(rows)
}

// GetLatestByTaskID 获取任务的最新执行日志
func (r *executionLogRepositoryImpl) GetLatestByTaskID(ctx context.Context, taskID string) (*model.ExecutionLog, error) {
	query := `
		SELECT id, task_id, execute_time, attempt_number, request_url, request_method,
			   request_headers, request_body, response_code, response_headers, response_body,
			   duration, is_success, should_retry, error_message, error_type, error_code,
			   remote_addr, dns_lookup_time, tcp_connect_time, tls_handshake_time, created_at
		FROM execution_logs 
		WHERE task_id = ?
		ORDER BY execute_time DESC
		LIMIT 1
	`

	row := r.db.QueryRowContext(ctx, query, taskID)
	log, err := r.scanExecutionLog(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // 没有执行日志是正常的
		}
		return nil, fmt.Errorf("failed to get latest execution log: %w", err)
	}

	return log, nil
}

// GetCallbackStatsByTimeRange 根据时间范围获取回调统计信息
func (r *executionLogRepositoryImpl) GetCallbackStatsByTimeRange(ctx context.Context, start, end time.Time) (*model.CallbackStats, error) {
	query := `
		SELECT 
			COUNT(*) as total,
			SUM(CASE WHEN is_success = 1 THEN 1 ELSE 0 END) as success,
			SUM(CASE WHEN error_type = 'timeout' THEN 1 ELSE 0 END) as timeout,
			SUM(CASE WHEN is_success = 0 THEN 1 ELSE 0 END) as error,
			AVG(duration) as avg_duration
		FROM execution_logs
		WHERE execute_time BETWEEN ? AND ?
	`

	var stats model.CallbackStats
	err := r.db.QueryRowContext(ctx, query, start, end).Scan(
		&stats.Total, &stats.Success, &stats.Timeout, &stats.Error, &stats.AvgDuration,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get callback stats: %w", err)
	}

	return &stats, nil
}

// GetCallbackDurations 获取回调执行时间列表（用于计算分位数）
func (r *executionLogRepositoryImpl) GetCallbackDurations(ctx context.Context, start, end time.Time) ([]float64, error) {
	query := `
		SELECT duration
		FROM execution_logs
		WHERE execute_time BETWEEN ? AND ? AND duration > 0
		ORDER BY duration
	`

	rows, err := r.db.QueryContext(ctx, query, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to get callback durations: %w", err)
	}
	defer rows.Close()

	var durations []float64
	for rows.Next() {
		var duration float64
		if err := rows.Scan(&duration); err != nil {
			return nil, fmt.Errorf("failed to scan duration: %w", err)
		}
		durations = append(durations, duration)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating duration rows: %w", err)
	}

	return durations, nil
}

// GetAverageExecutionDuration 获取平均执行时间
func (r *executionLogRepositoryImpl) GetAverageExecutionDuration(ctx context.Context, start, end time.Time) (float64, error) {
	query := `
		SELECT AVG(duration)
		FROM execution_logs
		WHERE execute_time BETWEEN ? AND ? AND duration > 0
	`

	var avgDuration sql.NullFloat64
	err := r.db.QueryRowContext(ctx, query, start, end).Scan(&avgDuration)
	if err != nil {
		return 0, fmt.Errorf("failed to get average execution duration: %w", err)
	}

	if !avgDuration.Valid {
		return 0, nil
	}

	return avgDuration.Float64, nil
}

// DeleteByTaskID 删除指定任务的所有执行日志
func (r *executionLogRepositoryImpl) DeleteByTaskID(ctx context.Context, taskID string) error {
	query := `DELETE FROM execution_logs WHERE task_id = ?`

	result, err := r.db.ExecContext(ctx, query, taskID)
	if err != nil {
		return fmt.Errorf("failed to delete execution logs by task ID: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	logx.Infof("Deleted %d execution logs for task: %s", rowsAffected, taskID)
	return nil
}

// DeleteOlderThan 删除指定时间之前的执行日志
func (r *executionLogRepositoryImpl) DeleteOlderThan(ctx context.Context, before time.Time, limit int) (int64, error) {
	query := `DELETE FROM execution_logs WHERE execute_time < ? LIMIT ?`

	result, err := r.db.ExecContext(ctx, query, before, limit)
	if err != nil {
		return 0, fmt.Errorf("failed to delete old execution logs: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	return rowsAffected, nil
}

// scanExecutionLog 扫描单个执行日志
func (r *executionLogRepositoryImpl) scanExecutionLog(row *sql.Row) (*model.ExecutionLog, error) {
	var log model.ExecutionLog
	var requestHeaders, responseHeaders []byte

	err := row.Scan(
		&log.ID, &log.TaskID, &log.ExecuteTime, &log.AttemptNumber,
		&log.RequestURL, &log.RequestMethod, &requestHeaders, &log.RequestBody,
		&log.ResponseCode, &responseHeaders, &log.ResponseBody, &log.Duration,
		&log.IsSuccess, &log.ShouldRetry, &log.ErrorMessage, &log.ErrorType,
		&log.ErrorCode, &log.RemoteAddr, &log.DNSLookupTime, &log.TCPConnectTime,
		&log.TLSHandshakeTime, &log.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	// 反序列化JSON字段
	if len(requestHeaders) > 0 {
		if err := json.Unmarshal(requestHeaders, &log.RequestHeaders); err != nil {
			return nil, fmt.Errorf("failed to unmarshal request headers: %w", err)
		}
	}

	if len(responseHeaders) > 0 {
		if err := json.Unmarshal(responseHeaders, &log.ResponseHeaders); err != nil {
			return nil, fmt.Errorf("failed to unmarshal response headers: %w", err)
		}
	}

	return &log, nil
}

// scanExecutionLogs 扫描多个执行日志
func (r *executionLogRepositoryImpl) scanExecutionLogs(rows *sql.Rows) ([]*model.ExecutionLog, error) {
	var logs []*model.ExecutionLog

	for rows.Next() {
		var log model.ExecutionLog
		var requestHeaders, responseHeaders []byte

		err := rows.Scan(
			&log.ID, &log.TaskID, &log.ExecuteTime, &log.AttemptNumber,
			&log.RequestURL, &log.RequestMethod, &requestHeaders, &log.RequestBody,
			&log.ResponseCode, &responseHeaders, &log.ResponseBody, &log.Duration,
			&log.IsSuccess, &log.ShouldRetry, &log.ErrorMessage, &log.ErrorType,
			&log.ErrorCode, &log.RemoteAddr, &log.DNSLookupTime, &log.TCPConnectTime,
			&log.TLSHandshakeTime, &log.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan execution log: %w", err)
		}

		// 反序列化JSON字段
		if len(requestHeaders) > 0 {
			if err := json.Unmarshal(requestHeaders, &log.RequestHeaders); err != nil {
				return nil, fmt.Errorf("failed to unmarshal request headers: %w", err)
			}
		}

		if len(responseHeaders) > 0 {
			if err := json.Unmarshal(responseHeaders, &log.ResponseHeaders); err != nil {
				return nil, fmt.Errorf("failed to unmarshal response headers: %w", err)
			}
		}

		logs = append(logs, &log)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating execution log rows: %w", err)
	}

	return logs, nil
}

// DeleteOldLogs 删除旧的执行日志
func (r *executionLogRepositoryImpl) DeleteOldLogs(ctx context.Context, cutoffTime time.Time, batchSize int) (int64, error) {
	var totalDeleted int64

	for {
		// 分批删除，避免长时间锁表
		query := `
			DELETE FROM execution_logs
			WHERE execute_time < ?
			LIMIT ?
		`

		result, err := r.db.ExecContext(ctx, query, cutoffTime, batchSize)
		if err != nil {
			return totalDeleted, fmt.Errorf("failed to delete old execution logs: %w", err)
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

	logx.Infof("Deleted %d old execution logs before %v", totalDeleted, cutoffTime)
	return totalDeleted, nil
}
