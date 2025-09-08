package service

import (
	"context"
	"fmt"
	"time"

	"message-center/internal/cleanup"

	"github.com/robfig/cron/v3"
	"github.com/zeromicro/go-zero/core/logx"
)

// CleanupService 数据清理服务接口
type CleanupService interface {
	// 获取清理配置
	GetCleanupConfigs(ctx context.Context) ([]*CleanupConfigResponse, error)

	// 更新清理配置
	UpdateCleanupConfig(ctx context.Context, req *UpdateCleanupConfigRequest) error

	// 手动触发清理
	TriggerManualCleanup(ctx context.Context, dataType string) (*CleanupResult, error)

	// 获取清理统计
	GetCleanupStatistics(ctx context.Context, req *CleanupStatsRequest) (*CleanupStatsResponse, error)

	// 启动定时清理
	StartScheduledCleanup(ctx context.Context) error

	// 停止定时清理
	StopScheduledCleanup() error

	// 获取清理状态
	GetCleanupStatus() *CleanupStatus

	// 获取清理监控指标
	GetCleanupMetrics() *CleanupMetricsSnapshot

	// 获取清理健康状态
	GetCleanupHealth() *CleanupHealthStatus

	// 重置清理监控指标
	ResetCleanupMetrics()
}

// CleanupConfigResponse 清理配置响应
type CleanupConfigResponse struct {
	ID            string     `json:"id"`
	DataType      string     `json:"data_type"`
	RetentionDays int        `json:"retention_days"`
	BatchSize     int        `json:"batch_size"`
	Enabled       bool       `json:"enabled"`
	LastCleanupAt *time.Time `json:"last_cleanup_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// UpdateCleanupConfigRequest 更新清理配置请求
type UpdateCleanupConfigRequest struct {
	DataType      string `json:"data_type" validate:"required"`
	RetentionDays int    `json:"retention_days" validate:"min=1,max=3650"`
	BatchSize     int    `json:"batch_size,optional" validate:"min=100,max=10000"`
	Enabled       bool   `json:"enabled"`
}

// CleanupResult 清理结果
type CleanupResult struct {
	TaskID       string     `json:"task_id"`
	DataType     string     `json:"data_type"`
	Status       string     `json:"status"` // running, completed, failed
	DeletedCount int        `json:"deleted_count"`
	Duration     string     `json:"duration"`
	StartTime    time.Time  `json:"start_time"`
	EndTime      *time.Time `json:"end_time,omitempty"`
	ErrorMessage string     `json:"error_message,omitempty"`
}

// CleanupStatsRequest 清理统计请求
type CleanupStatsRequest struct {
	DataType string `form:"data_type,optional"`
	Days     int    `form:"days,default=7" validate:"min=1,max=90"`
	Page     int    `form:"page,default=1" validate:"min=1"`
	PageSize int    `form:"page_size,default=10" validate:"min=1,max=100"`
}

// CleanupStatsResponse 清理统计响应
type CleanupStatsResponse struct {
	Statistics []CleanupStatistic `json:"statistics"`
	Summary    CleanupSummary     `json:"summary"`
	Total      int64              `json:"total"`
	Page       int                `json:"page"`
	Size       int                `json:"size"`
}

// CleanupStatistic 清理统计项
type CleanupStatistic struct {
	ID           string    `json:"id"`
	DataType     string    `json:"data_type"`
	DeletedCount int       `json:"deleted_count"`
	Duration     string    `json:"duration"`
	Success      bool      `json:"success"`
	StartTime    time.Time `json:"start_time"`
	EndTime      time.Time `json:"end_time"`
	ErrorMessage string    `json:"error_message,omitempty"`
}

// CleanupSummary 清理汇总
type CleanupSummary struct {
	TotalCleanups   int     `json:"total_cleanups"`
	SuccessfulRuns  int     `json:"successful_runs"`
	FailedRuns      int     `json:"failed_runs"`
	SuccessRate     float64 `json:"success_rate"`
	TotalDeleted    int     `json:"total_deleted"`
	AverageDuration string  `json:"average_duration"`
}

// CleanupStatus 清理状态
type CleanupStatus struct {
	SchedulerRunning bool                 `json:"scheduler_running"`
	ActiveTasks      []CleanupResult      `json:"active_tasks"`
	NextScheduled    map[string]time.Time `json:"next_scheduled"`
	LastExecution    map[string]time.Time `json:"last_execution"`
}

// DefaultCleanupService 默认清理服务实现
type DefaultCleanupService struct {
	cleanupService        cleanup.CleanupService
	alertService          AlertService
	monitorService        MonitorService
	cleanupMonitorService CleanupMonitorService

	// 定时调度器
	scheduler *cron.Cron
	isRunning bool

	// 活跃任务跟踪
	activeTasks map[string]*CleanupResult
}

// NewCleanupService 创建清理服务
func NewCleanupService(
	cleanupService cleanup.CleanupService,
	alertService AlertService,
	monitorService MonitorService,
) CleanupService {
	// 创建清理监控服务
	cleanupMonitorService := NewCleanupMonitorService(alertService, monitorService)

	return &DefaultCleanupService{
		cleanupService:        cleanupService,
		alertService:          alertService,
		monitorService:        monitorService,
		cleanupMonitorService: cleanupMonitorService,
		scheduler:             cron.New(cron.WithSeconds()),
		activeTasks:           make(map[string]*CleanupResult),
	}
}

// GetCleanupConfigs 获取清理配置
func (s *DefaultCleanupService) GetCleanupConfigs(ctx context.Context) ([]*CleanupConfigResponse, error) {
	configs, err := s.cleanupService.GetConfigs(ctx)
	if err != nil {
		return nil, fmt.Errorf("get cleanup configs failed: %w", err)
	}

	responses := make([]*CleanupConfigResponse, len(configs))
	for i, config := range configs {
		resp := &CleanupConfigResponse{
			ID:            config.ID,
			DataType:      config.DataType,
			RetentionDays: config.RetentionDays,
			BatchSize:     config.BatchSize,
			Enabled:       config.Enabled,
		}

		if !config.LastCleanupAt.IsZero() {
			resp.LastCleanupAt = &config.LastCleanupAt
		}

		responses[i] = resp
	}

	return responses, nil
}

// UpdateCleanupConfig 更新清理配置
func (s *DefaultCleanupService) UpdateCleanupConfig(ctx context.Context, req *UpdateCleanupConfigRequest) error {
	// 验证请求参数
	if err := s.validateUpdateRequest(req); err != nil {
		return fmt.Errorf("invalid request: %w", err)
	}

	// 更新配置
	err := s.cleanupService.UpdateConfig(ctx, req.DataType, req.RetentionDays, req.Enabled)
	if err != nil {
		return fmt.Errorf("update cleanup config failed: %w", err)
	}

	logx.Infof("cleanup config updated: data_type=%s, retention_days=%d, enabled=%v",
		req.DataType, req.RetentionDays, req.Enabled)

	return nil
}

// TriggerManualCleanup 手动触发清理
func (s *DefaultCleanupService) TriggerManualCleanup(ctx context.Context, dataType string) (*CleanupResult, error) {
	// 生成任务ID
	taskID := fmt.Sprintf("manual_%s_%d", dataType, time.Now().Unix())

	// 创建清理结果
	result := &CleanupResult{
		TaskID:    taskID,
		DataType:  dataType,
		Status:    "running",
		StartTime: time.Now(),
	}

	// 添加到活跃任务
	s.activeTasks[taskID] = result

	// 异步执行清理
	go func() {
		defer func() {
			// 清理完成后从活跃任务中移除
			delete(s.activeTasks, taskID)
		}()

		startTime := time.Now()
		err := s.cleanupService.ManualCleanup(ctx, dataType)
		endTime := time.Now()
		duration := endTime.Sub(startTime)

		// 更新结果
		result.EndTime = &endTime
		result.Duration = duration.String()

		success := err == nil
		if err != nil {
			result.Status = "failed"
			result.ErrorMessage = err.Error()

			// 记录清理错误到监控系统
			s.cleanupMonitorService.RecordCleanupError(dataType, "manual_cleanup_error", err.Error())

			// 发送告警
			s.alertService.TriggerAlert(ctx, &AlertRequest{
				Level:   "warning",
				Title:   "数据清理失败",
				Message: fmt.Sprintf("手动清理%s失败: %v", dataType, err),
				Metadata: map[string]interface{}{
					"data_type": dataType,
					"task_id":   taskID,
					"duration":  duration.String(),
				},
			})

			logx.Errorf("manual cleanup failed: data_type=%s, task_id=%s, error=%v", dataType, taskID, err)
		} else {
			result.Status = "completed"
			logx.Infof("manual cleanup completed: data_type=%s, task_id=%s, duration=%v", dataType, taskID, duration)
		}

		// 记录清理指标到监控系统
		s.cleanupMonitorService.RecordCleanupMetrics(dataType, result.DeletedCount, duration, success)

		// 记录监控指标到主监控系统
		if s.monitorService != nil {
			s.monitorService.RecordError("cleanup_execution", dataType,
				fmt.Sprintf("manual cleanup %s: %s", result.Status, result.ErrorMessage))
		}
	}()

	logx.Infof("manual cleanup triggered: data_type=%s, task_id=%s", dataType, taskID)
	return result, nil
}

// GetCleanupStatistics 获取清理统计
func (s *DefaultCleanupService) GetCleanupStatistics(ctx context.Context, req *CleanupStatsRequest) (*CleanupStatsResponse, error) {
	// 获取统计数据
	stats, err := s.cleanupService.GetCleanupStats(ctx, req.Days)
	if err != nil {
		return nil, fmt.Errorf("get cleanup stats failed: %w", err)
	}

	// 过滤数据类型
	var filteredStats []*cleanup.CleanupStats
	if req.DataType != "" {
		for _, stat := range stats {
			if stat.DataType == req.DataType {
				filteredStats = append(filteredStats, stat)
			}
		}
	} else {
		filteredStats = stats
	}

	// 分页处理
	total := int64(len(filteredStats))
	start := (req.Page - 1) * req.PageSize
	end := start + req.PageSize
	if start >= len(filteredStats) {
		filteredStats = []*cleanup.CleanupStats{}
	} else {
		if end > len(filteredStats) {
			end = len(filteredStats)
		}
		filteredStats = filteredStats[start:end]
	}

	// 转换为响应格式
	statistics := make([]CleanupStatistic, len(filteredStats))
	for i, stat := range filteredStats {
		statistics[i] = CleanupStatistic{
			ID:           stat.ID,
			DataType:     stat.DataType,
			DeletedCount: stat.DeletedCount,
			Duration:     stat.Duration.String(),
			Success:      stat.Success,
			StartTime:    stat.StartTime,
			EndTime:      stat.EndTime,
			ErrorMessage: stat.ErrorMessage,
		}
	}

	// 计算汇总信息
	summary := s.calculateSummary(stats)

	return &CleanupStatsResponse{
		Statistics: statistics,
		Summary:    summary,
		Total:      total,
		Page:       req.Page,
		Size:       len(statistics),
	}, nil
}

// StartScheduledCleanup 启动定时清理
func (s *DefaultCleanupService) StartScheduledCleanup(ctx context.Context) error {
	if s.isRunning {
		return fmt.Errorf("scheduled cleanup is already running")
	}

	// 添加定时任务 - 每天凌晨2点执行
	_, err := s.scheduler.AddFunc("0 0 2 * * *", func() {
		cleanupCtx := context.Background()
		err := s.cleanupService.ExecuteScheduledCleanup(cleanupCtx)
		if err != nil {
			logx.Errorf("scheduled cleanup failed: %v", err)

			// 发送告警
			s.alertService.TriggerAlert(cleanupCtx, &AlertRequest{
				Level:   "critical",
				Title:   "定时清理失败",
				Message: fmt.Sprintf("定时清理执行失败: %v", err),
				Metadata: map[string]interface{}{
					"error": err.Error(),
					"time":  time.Now().Format(time.RFC3339),
				},
			})
		} else {
			logx.Info("scheduled cleanup completed successfully")
		}
	})

	if err != nil {
		return fmt.Errorf("add scheduled cleanup job failed: %w", err)
	}

	// 启动调度器
	s.scheduler.Start()
	s.isRunning = true

	logx.Info("scheduled cleanup started")
	return nil
}

// StopScheduledCleanup 停止定时清理
func (s *DefaultCleanupService) StopScheduledCleanup() error {
	if !s.isRunning {
		return fmt.Errorf("scheduled cleanup is not running")
	}

	// 停止调度器
	ctx := s.scheduler.Stop()
	<-ctx.Done()

	s.isRunning = false
	logx.Info("scheduled cleanup stopped")
	return nil
}

// GetCleanupStatus 获取清理状态
func (s *DefaultCleanupService) GetCleanupStatus() *CleanupStatus {
	status := &CleanupStatus{
		SchedulerRunning: s.isRunning,
		ActiveTasks:      make([]CleanupResult, 0, len(s.activeTasks)),
		NextScheduled:    make(map[string]time.Time),
		LastExecution:    make(map[string]time.Time),
	}

	// 获取活跃任务
	for _, task := range s.activeTasks {
		status.ActiveTasks = append(status.ActiveTasks, *task)
	}

	// 获取下次调度时间
	if s.isRunning {
		entries := s.scheduler.Entries()
		for _, entry := range entries {
			status.NextScheduled["scheduled_cleanup"] = entry.Next
		}
	}

	return status
}

// validateUpdateRequest 验证更新请求
func (s *DefaultCleanupService) validateUpdateRequest(req *UpdateCleanupConfigRequest) error {
	if req.DataType == "" {
		return fmt.Errorf("data_type cannot be empty")
	}

	validDataTypes := []string{"messages", "message_logs", "delay_tasks", "message_process_status", "cleanup_stats"}
	isValid := false
	for _, validType := range validDataTypes {
		if req.DataType == validType {
			isValid = true
			break
		}
	}
	if !isValid {
		return fmt.Errorf("invalid data_type: %s", req.DataType)
	}

	if req.RetentionDays < 1 || req.RetentionDays > 3650 {
		return fmt.Errorf("retention_days must be between 1 and 3650")
	}

	if req.BatchSize != 0 && (req.BatchSize < 100 || req.BatchSize > 10000) {
		return fmt.Errorf("batch_size must be between 100 and 10000")
	}

	return nil
}

// calculateSummary 计算汇总信息
func (s *DefaultCleanupService) calculateSummary(stats []*cleanup.CleanupStats) CleanupSummary {
	summary := CleanupSummary{}

	if len(stats) == 0 {
		return summary
	}

	var totalDuration time.Duration
	for _, stat := range stats {
		summary.TotalCleanups++
		summary.TotalDeleted += stat.DeletedCount
		totalDuration += stat.Duration

		if stat.Success {
			summary.SuccessfulRuns++
		} else {
			summary.FailedRuns++
		}
	}

	if summary.TotalCleanups > 0 {
		summary.SuccessRate = float64(summary.SuccessfulRuns) / float64(summary.TotalCleanups)
		avgDuration := totalDuration / time.Duration(summary.TotalCleanups)
		summary.AverageDuration = avgDuration.String()
	}

	return summary
}

// GetCleanupMetrics 获取清理监控指标
func (s *DefaultCleanupService) GetCleanupMetrics() *CleanupMetricsSnapshot {
	return s.cleanupMonitorService.GetCleanupMetricsSnapshot()
}

// GetCleanupHealth 获取清理健康状态
func (s *DefaultCleanupService) GetCleanupHealth() *CleanupHealthStatus {
	return s.cleanupMonitorService.GetCleanupHealthStatus()
}

// ResetCleanupMetrics 重置清理监控指标
func (s *DefaultCleanupService) ResetCleanupMetrics() {
	s.cleanupMonitorService.ResetCleanupMetrics()
}
