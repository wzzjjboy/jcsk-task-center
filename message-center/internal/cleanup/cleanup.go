package cleanup

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// CleanupConfig 清理配置
type CleanupConfig struct {
	ID            string    `json:"id"`
	DataType      string    `json:"data_type"`      // messages, message_logs, delay_tasks等
	RetentionDays int       `json:"retention_days"` // 保留天数
	BatchSize     int       `json:"batch_size"`     // 批量删除大小
	Enabled       bool      `json:"enabled"`        // 是否启用
	LastCleanupAt time.Time `json:"last_cleanup_at"` // 上次清理时间
}

// CleanupStats 清理统计
type CleanupStats struct {
	ID           string        `json:"id"`
	DataType     string        `json:"data_type"`
	DeletedCount int           `json:"deleted_count"`
	Duration     time.Duration `json:"duration"`
	StartTime    time.Time     `json:"start_time"`
	EndTime      time.Time     `json:"end_time"`
	Success      bool          `json:"success"`
	ErrorMessage string        `json:"error_message,omitempty"`
}

// CleanupService 数据清理服务接口
type CleanupService interface {
	// 获取清理配置
	GetConfigs(ctx context.Context) ([]*CleanupConfig, error)
	
	// 更新清理配置
	UpdateConfig(ctx context.Context, dataType string, retentionDays int, enabled bool) error
	
	// 手动触发清理
	ManualCleanup(ctx context.Context, dataType string) error
	
	// 执行定时清理
	ExecuteScheduledCleanup(ctx context.Context) error
	
	// 获取清理统计
	GetCleanupStats(ctx context.Context, days int) ([]*CleanupStats, error)
	
	// 记录清理统计
	RecordCleanupStats(ctx context.Context, stats *CleanupStats) error
}

// CleanupExecutor 清理执行器接口
type CleanupExecutor interface {
	// 清理指定类型的数据
	CleanupByType(ctx context.Context, config *CleanupConfig) (*CleanupStats, error)
	
	// 清理消息数据
	CleanupMessages(ctx context.Context, cutoffTime time.Time, batchSize int) (int, error)
	
	// 清理消息日志
	CleanupMessageLogs(ctx context.Context, cutoffTime time.Time, batchSize int) (int, error)
	
	// 清理延时任务
	CleanupDelayTasks(ctx context.Context, cutoffTime time.Time, batchSize int) (int, error)
	
	// 清理消息处理状态
	CleanupMessageProcessStatus(ctx context.Context, cutoffTime time.Time, batchSize int) (int, error)
	
	// 清理清理统计数据
	CleanupCleanupStats(ctx context.Context, cutoffTime time.Time, batchSize int) (int, error)
}

// CleanupScheduler 清理调度器接口
type CleanupScheduler interface {
	// 启动定时清理
	Start(ctx context.Context) error
	
	// 停止定时清理
	Stop() error
	
	// 添加清理任务
	AddCleanupJob(dataType string, cronExpr string) error
	
	// 移除清理任务
	RemoveCleanupJob(dataType string) error
}

// DefaultCleanupService 默认清理服务实现
type DefaultCleanupService struct {
	db       *sql.DB
	executor CleanupExecutor
}

// NewCleanupService 创建清理服务
func NewCleanupService(db *sql.DB) CleanupService {
	return &DefaultCleanupService{
		db:       db,
		executor: NewCleanupExecutor(db),
	}
}

// GetConfigs 获取清理配置
func (s *DefaultCleanupService) GetConfigs(ctx context.Context) ([]*CleanupConfig, error) {
	query := `
		SELECT id, data_type, retention_days, enabled, last_cleanup_at, created_at, updated_at
		FROM cleanup_configs
		ORDER BY data_type
	`
	
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query cleanup configs failed: %w", err)
	}
	defer rows.Close()
	
	var configs []*CleanupConfig
	for rows.Next() {
		var config CleanupConfig
		var lastCleanupAt sql.NullTime
		var createdAt, updatedAt time.Time
		
		err := rows.Scan(
			&config.ID,
			&config.DataType,
			&config.RetentionDays,
			&config.Enabled,
			&lastCleanupAt,
			&createdAt,
			&updatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan cleanup config failed: %w", err)
		}
		
		if lastCleanupAt.Valid {
			config.LastCleanupAt = lastCleanupAt.Time
		}
		
		configs = append(configs, &config)
	}
	
	return configs, nil
}

// UpdateConfig 更新清理配置
func (s *DefaultCleanupService) UpdateConfig(ctx context.Context, dataType string, retentionDays int, enabled bool) error {
	query := `
		UPDATE cleanup_configs 
		SET retention_days = ?, enabled = ?, updated_at = CURRENT_TIMESTAMP
		WHERE data_type = ?
	`
	
	_, err := s.db.ExecContext(ctx, query, retentionDays, enabled, dataType)
	if err != nil {
		return fmt.Errorf("update cleanup config failed: %w", err)
	}
	
	return nil
}

// ManualCleanup 手动触发清理
func (s *DefaultCleanupService) ManualCleanup(ctx context.Context, dataType string) error {
	// 获取配置
	configs, err := s.GetConfigs(ctx)
	if err != nil {
		return fmt.Errorf("get cleanup configs failed: %w", err)
	}
	
	var targetConfig *CleanupConfig
	for _, config := range configs {
		if config.DataType == dataType {
			targetConfig = config
			break
		}
	}
	
	if targetConfig == nil {
		return fmt.Errorf("cleanup config not found for data type: %s", dataType)
	}
	
	// 执行清理
	stats, err := s.executor.CleanupByType(ctx, targetConfig)
	if err != nil {
		return fmt.Errorf("cleanup execution failed: %w", err)
	}
	
	// 记录统计
	return s.RecordCleanupStats(ctx, stats)
}

// ExecuteScheduledCleanup 执行定时清理
func (s *DefaultCleanupService) ExecuteScheduledCleanup(ctx context.Context) error {
	configs, err := s.GetConfigs(ctx)
	if err != nil {
		return fmt.Errorf("get cleanup configs failed: %w", err)
	}
	
	for _, config := range configs {
		if !config.Enabled {
			continue
		}
		
		stats, err := s.executor.CleanupByType(ctx, config)
		if err != nil {
			// 记录错误但继续处理其他配置
			stats = &CleanupStats{
				DataType:     config.DataType,
				Success:      false,
				ErrorMessage: err.Error(),
				StartTime:    time.Now(),
				EndTime:      time.Now(),
			}
		}
		
		// 记录统计
		if recordErr := s.RecordCleanupStats(ctx, stats); recordErr != nil {
			// 记录统计失败不影响清理流程
			fmt.Printf("record cleanup stats failed: %v\n", recordErr)
		}
	}
	
	return nil
}

// GetCleanupStats 获取清理统计
func (s *DefaultCleanupService) GetCleanupStats(ctx context.Context, days int) ([]*CleanupStats, error) {
	query := `
		SELECT id, data_type, deleted_count, duration_ms, success, error_message, start_time, end_time
		FROM cleanup_stats
		WHERE start_time >= DATE_SUB(NOW(), INTERVAL ? DAY)
		ORDER BY start_time DESC
	`
	
	rows, err := s.db.QueryContext(ctx, query, days)
	if err != nil {
		return nil, fmt.Errorf("query cleanup stats failed: %w", err)
	}
	defer rows.Close()
	
	var statsList []*CleanupStats
	for rows.Next() {
		var stats CleanupStats
		var durationMs int64
		var errorMessage sql.NullString
		
		err := rows.Scan(
			&stats.ID,
			&stats.DataType,
			&stats.DeletedCount,
			&durationMs,
			&stats.Success,
			&errorMessage,
			&stats.StartTime,
			&stats.EndTime,
		)
		if err != nil {
			return nil, fmt.Errorf("scan cleanup stats failed: %w", err)
		}
		
		stats.Duration = time.Duration(durationMs) * time.Millisecond
		if errorMessage.Valid {
			stats.ErrorMessage = errorMessage.String
		}
		
		statsList = append(statsList, &stats)
	}
	
	return statsList, nil
}

// RecordCleanupStats 记录清理统计
func (s *DefaultCleanupService) RecordCleanupStats(ctx context.Context, stats *CleanupStats) error {
	query := `
		INSERT INTO cleanup_stats (id, data_type, deleted_count, duration_ms, success, error_message, start_time, end_time)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	
	// 生成ID
	if stats.ID == "" {
		stats.ID = fmt.Sprintf("cleanup_%s_%d", stats.DataType, time.Now().Unix())
	}
	
	_, err := s.db.ExecContext(ctx, query,
		stats.ID,
		stats.DataType,
		stats.DeletedCount,
		int64(stats.Duration/time.Millisecond),
		stats.Success,
		stats.ErrorMessage,
		stats.StartTime,
		stats.EndTime,
	)
	
	if err != nil {
		return fmt.Errorf("insert cleanup stats failed: %w", err)
	}
	
	return nil
}

// DefaultCleanupExecutor 默认清理执行器实现
type DefaultCleanupExecutor struct {
	db *sql.DB
}

// NewCleanupExecutor 创建清理执行器
func NewCleanupExecutor(db *sql.DB) CleanupExecutor {
	return &DefaultCleanupExecutor{
		db: db,
	}
}

// CleanupByType 清理指定类型的数据
func (e *DefaultCleanupExecutor) CleanupByType(ctx context.Context, config *CleanupConfig) (*CleanupStats, error) {
	stats := &CleanupStats{
		DataType:  config.DataType,
		StartTime: time.Now(),
		Success:   true,
	}
	
	cutoffTime := time.Now().AddDate(0, 0, -config.RetentionDays)
	batchSize := config.BatchSize
	if batchSize <= 0 {
		batchSize = 1000 // 默认批次大小
	}
	
	var deletedCount int
	var err error
	
	switch config.DataType {
	case "messages":
		deletedCount, err = e.CleanupMessages(ctx, cutoffTime, batchSize)
	case "message_logs":
		deletedCount, err = e.CleanupMessageLogs(ctx, cutoffTime, batchSize)
	case "delay_tasks":
		deletedCount, err = e.CleanupDelayTasks(ctx, cutoffTime, batchSize)
	case "message_process_status":
		deletedCount, err = e.CleanupMessageProcessStatus(ctx, cutoffTime, batchSize)
	case "cleanup_stats":
		deletedCount, err = e.CleanupCleanupStats(ctx, cutoffTime, batchSize)
	default:
		err = fmt.Errorf("unsupported data type: %s", config.DataType)
	}
	
	stats.EndTime = time.Now()
	stats.Duration = stats.EndTime.Sub(stats.StartTime)
	stats.DeletedCount = deletedCount
	
	if err != nil {
		stats.Success = false
		stats.ErrorMessage = err.Error()
	}
	
	return stats, err
}

// CleanupMessages 清理消息数据
func (e *DefaultCleanupExecutor) CleanupMessages(ctx context.Context, cutoffTime time.Time, batchSize int) (int, error) {
	// 级联清理：先清理关联表，再清理主表
	totalDeleted := 0
	
	// 1. 清理message_logs
	deletedLogs, err := e.CleanupMessageLogs(ctx, cutoffTime, batchSize)
	if err != nil {
		return 0, fmt.Errorf("cleanup message_logs failed: %w", err)
	}
	totalDeleted += deletedLogs
	
	// 2. 清理message_process_status
	deletedStatus, err := e.CleanupMessageProcessStatus(ctx, cutoffTime, batchSize)
	if err != nil {
		return 0, fmt.Errorf("cleanup message_process_status failed: %w", err)
	}
	totalDeleted += deletedStatus
	
	// 3. 清理delay_tasks
	deletedTasks, err := e.CleanupDelayTasks(ctx, cutoffTime, batchSize)
	if err != nil {
		return 0, fmt.Errorf("cleanup delay_tasks failed: %w", err)
	}
	totalDeleted += deletedTasks
	
	// 4. 最后清理messages主表
	for {
		query := `
			DELETE FROM messages 
			WHERE created_at < ? 
			LIMIT ?
		`
		
		result, err := e.db.ExecContext(ctx, query, cutoffTime, batchSize)
		if err != nil {
			return totalDeleted, fmt.Errorf("delete messages failed: %w", err)
		}
		
		affected, _ := result.RowsAffected()
		totalDeleted += int(affected)
		
		// 如果删除数量小于批次大小，说明清理完成
		if affected < int64(batchSize) {
			break
		}
		
		// 短暂休息，避免对数据库造成过大压力
		time.Sleep(100 * time.Millisecond)
	}
	
	return totalDeleted, nil
}

// CleanupMessageLogs 清理消息日志
func (e *DefaultCleanupExecutor) CleanupMessageLogs(ctx context.Context, cutoffTime time.Time, batchSize int) (int, error) {
	totalDeleted := 0
	
	for {
		query := `
			DELETE FROM message_logs 
			WHERE created_at < ? 
			LIMIT ?
		`
		
		result, err := e.db.ExecContext(ctx, query, cutoffTime, batchSize)
		if err != nil {
			return totalDeleted, fmt.Errorf("delete message_logs failed: %w", err)
		}
		
		affected, _ := result.RowsAffected()
		totalDeleted += int(affected)
		
		if affected < int64(batchSize) {
			break
		}
		
		time.Sleep(100 * time.Millisecond)
	}
	
	return totalDeleted, nil
}

// CleanupDelayTasks 清理延时任务
func (e *DefaultCleanupExecutor) CleanupDelayTasks(ctx context.Context, cutoffTime time.Time, batchSize int) (int, error) {
	totalDeleted := 0
	
	for {
		query := `
			DELETE FROM delay_tasks 
			WHERE created_at < ? 
			LIMIT ?
		`
		
		result, err := e.db.ExecContext(ctx, query, cutoffTime, batchSize)
		if err != nil {
			return totalDeleted, fmt.Errorf("delete delay_tasks failed: %w", err)
		}
		
		affected, _ := result.RowsAffected()
		totalDeleted += int(affected)
		
		if affected < int64(batchSize) {
			break
		}
		
		time.Sleep(100 * time.Millisecond)
	}
	
	return totalDeleted, nil
}

// CleanupMessageProcessStatus 清理消息处理状态
func (e *DefaultCleanupExecutor) CleanupMessageProcessStatus(ctx context.Context, cutoffTime time.Time, batchSize int) (int, error) {
	totalDeleted := 0
	
	for {
		query := `
			DELETE FROM message_process_status 
			WHERE created_at < ? 
			LIMIT ?
		`
		
		result, err := e.db.ExecContext(ctx, query, cutoffTime, batchSize)
		if err != nil {
			return totalDeleted, fmt.Errorf("delete message_process_status failed: %w", err)
		}
		
		affected, _ := result.RowsAffected()
		totalDeleted += int(affected)
		
		if affected < int64(batchSize) {
			break
		}
		
		time.Sleep(100 * time.Millisecond)
	}
	
	return totalDeleted, nil
}

// CleanupCleanupStats 清理清理统计数据
func (e *DefaultCleanupExecutor) CleanupCleanupStats(ctx context.Context, cutoffTime time.Time, batchSize int) (int, error) {
	totalDeleted := 0
	
	for {
		query := `
			DELETE FROM cleanup_stats 
			WHERE created_at < ? 
			LIMIT ?
		`
		
		result, err := e.db.ExecContext(ctx, query, cutoffTime, batchSize)
		if err != nil {
			return totalDeleted, fmt.Errorf("delete cleanup_stats failed: %w", err)
		}
		
		affected, _ := result.RowsAffected()
		totalDeleted += int(affected)
		
		if affected < int64(batchSize) {
			break
		}
		
		time.Sleep(100 * time.Millisecond)
	}
	
	return totalDeleted, nil
}
