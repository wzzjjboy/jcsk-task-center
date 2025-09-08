package cleanup

import (
	"context"
	"fmt"
	"time"

	"task-center/internal/config"
	"task-center/internal/model"
	"task-center/internal/repository"

	"github.com/robfig/cron/v3"
	"github.com/zeromicro/go-zero/core/logx"
)

// DataCleanupService 数据清理服务接口
type DataCleanupService interface {
	Start(ctx context.Context) error
	Stop() error
	CleanupExecutionLogs(ctx context.Context, retentionDays int) (*CleanupResult, error)
	CleanupTasks(ctx context.Context, status model.TaskStatus, retentionDays int) (*CleanupResult, error)
	CleanupTaskMetrics(ctx context.Context, retentionDays int) (*CleanupResult, error)
	CleanupCallbackMetrics(ctx context.Context, retentionDays int) (*CleanupResult, error)
	GetCleanupStats(ctx context.Context) (*CleanupStats, error)
}

// CleanupResult 清理结果
type CleanupResult struct {
	DeletedCount  int64         `json:"deleted_count"`
	StartTime     time.Time     `json:"start_time"`
	EndTime       time.Time     `json:"end_time"`
	Duration      time.Duration `json:"duration"`
	Error         string        `json:"error,omitempty"`
	TableName     string        `json:"table_name"`
	RetentionDays int           `json:"retention_days"`
}

// CleanupStats 清理统计信息
type CleanupStats struct {
	LastCleanupTime   time.Time        `json:"last_cleanup_time"`
	TotalCleanupCount int64            `json:"total_cleanup_count"`
	CleanupResults    []*CleanupResult `json:"cleanup_results"`
	NextScheduledTime time.Time        `json:"next_scheduled_time"`
	CleanupStatus     string           `json:"cleanup_status"`
	RetentionPolicies map[string]int   `json:"retention_policies"`
}

// dataCleanupServiceImpl 数据清理服务实现
type dataCleanupServiceImpl struct {
	config            config.CleanupConfig
	taskRepo          repository.TaskRepository
	logRepo           repository.ExecutionLogRepository
	metricRepo        repository.MetricRepository
	cron              *cron.Cron
	isRunning         bool
	lastCleanupTime   time.Time
	cleanupResults    []*CleanupResult
	totalCleanupCount int64
	cleanupPolicies   map[string]*CleanupPolicy
	alertHandler      AlertHandler
}

// CleanupPolicy 清理策略
type CleanupPolicy struct {
	Name          string        `json:"name"`
	TableName     string        `json:"table_name"`
	RetentionDays int           `json:"retention_days"`
	BatchSize     int           `json:"batch_size"`
	Enabled       bool          `json:"enabled"`
	Schedule      string        `json:"schedule,omitempty"` // 独立调度，为空则使用全局调度
	MaxDuration   time.Duration `json:"max_duration"`       // 最大执行时间
	Priority      int           `json:"priority"`           // 优先级，数字越小优先级越高
}

// AlertHandler 告警处理器接口
type AlertHandler interface {
	SendCleanupAlert(ctx context.Context, alertType string, message string, result *CleanupResult) error
}

// NewDataCleanupService 创建数据清理服务
func NewDataCleanupService(
	cfg config.CleanupConfig,
	taskRepo repository.TaskRepository,
	logRepo repository.ExecutionLogRepository,
	metricRepo repository.MetricRepository,
) DataCleanupService {
	service := &dataCleanupServiceImpl{
		config:          cfg,
		taskRepo:        taskRepo,
		logRepo:         logRepo,
		metricRepo:      metricRepo,
		cron:            cron.New(),
		cleanupResults:  make([]*CleanupResult, 0),
		cleanupPolicies: make(map[string]*CleanupPolicy),
	}

	// 初始化默认清理策略
	service.initializeDefaultPolicies()

	return service
}

// NewDataCleanupServiceWithAlert 创建带告警的数据清理服务
func NewDataCleanupServiceWithAlert(
	cfg config.CleanupConfig,
	taskRepo repository.TaskRepository,
	logRepo repository.ExecutionLogRepository,
	metricRepo repository.MetricRepository,
	alertHandler AlertHandler,
) DataCleanupService {
	service := &dataCleanupServiceImpl{
		config:          cfg,
		taskRepo:        taskRepo,
		logRepo:         logRepo,
		metricRepo:      metricRepo,
		cron:            cron.New(),
		cleanupResults:  make([]*CleanupResult, 0),
		cleanupPolicies: make(map[string]*CleanupPolicy),
		alertHandler:    alertHandler,
	}

	// 初始化默认清理策略
	service.initializeDefaultPolicies()

	return service
}

// initializeDefaultPolicies 初始化默认清理策略
func (s *dataCleanupServiceImpl) initializeDefaultPolicies() {
	// 执行日志清理策略
	if s.config.LogRetentionDays > 0 {
		s.cleanupPolicies["execution_logs"] = &CleanupPolicy{
			Name:          "execution_logs",
			TableName:     "execution_logs",
			RetentionDays: s.config.LogRetentionDays,
			BatchSize:     s.config.BatchSize,
			Enabled:       true,
			MaxDuration:   30 * time.Minute,
			Priority:      1,
		}
	}

	// 已完成任务清理策略
	if s.config.TaskRetentionDays > 0 {
		s.cleanupPolicies["completed_tasks"] = &CleanupPolicy{
			Name:          "completed_tasks",
			TableName:     "tasks",
			RetentionDays: s.config.TaskRetentionDays,
			BatchSize:     s.config.BatchSize,
			Enabled:       true,
			MaxDuration:   20 * time.Minute,
			Priority:      2,
		}

		s.cleanupPolicies["cancelled_tasks"] = &CleanupPolicy{
			Name:          "cancelled_tasks",
			TableName:     "tasks",
			RetentionDays: s.config.TaskRetentionDays,
			BatchSize:     s.config.BatchSize,
			Enabled:       true,
			MaxDuration:   20 * time.Minute,
			Priority:      3,
		}
	}

	// 指标数据清理策略
	if s.config.MetricRetentionDays > 0 {
		s.cleanupPolicies["task_metrics"] = &CleanupPolicy{
			Name:          "task_metrics",
			TableName:     "task_metrics",
			RetentionDays: s.config.MetricRetentionDays,
			BatchSize:     s.config.BatchSize,
			Enabled:       true,
			MaxDuration:   15 * time.Minute,
			Priority:      4,
		}

		s.cleanupPolicies["callback_metrics"] = &CleanupPolicy{
			Name:          "callback_metrics",
			TableName:     "callback_metrics",
			RetentionDays: s.config.MetricRetentionDays,
			BatchSize:     s.config.BatchSize,
			Enabled:       true,
			MaxDuration:   15 * time.Minute,
			Priority:      5,
		}
	}
}

// Start 启动数据清理服务
func (s *dataCleanupServiceImpl) Start(ctx context.Context) error {
	if !s.config.Enabled {
		logx.Info("Data cleanup service is disabled")
		return nil
	}

	if s.isRunning {
		return fmt.Errorf("cleanup service is already running")
	}

	// 添加定时任务
	_, err := s.cron.AddFunc(s.config.Schedule, func() {
		s.performScheduledCleanup(context.Background())
	})
	if err != nil {
		return fmt.Errorf("failed to add cleanup cron job: %w", err)
	}

	// 启动cron调度器
	s.cron.Start()
	s.isRunning = true

	logx.Infof("Data cleanup service started with schedule: %s", s.config.Schedule)
	return nil
}

// Stop 停止数据清理服务
func (s *dataCleanupServiceImpl) Stop() error {
	if !s.isRunning {
		return nil
	}

	s.cron.Stop()
	s.isRunning = false

	logx.Info("Data cleanup service stopped")
	return nil
}

// performScheduledCleanup 执行定时清理
func (s *dataCleanupServiceImpl) performScheduledCleanup(ctx context.Context) {
	logx.Info("Starting scheduled data cleanup...")
	startTime := time.Now()

	var allResults []*CleanupResult

	// 清理执行日志
	if s.config.LogRetentionDays > 0 {
		result, err := s.CleanupExecutionLogs(ctx, s.config.LogRetentionDays)
		if err != nil {
			logx.Errorf("Failed to cleanup execution logs: %v", err)
		} else {
			allResults = append(allResults, result)
		}
	}

	// 清理已完成的任务
	if s.config.TaskRetentionDays > 0 {
		completedResult, err := s.CleanupTasks(ctx, model.TaskStatusCompleted, s.config.TaskRetentionDays)
		if err != nil {
			logx.Errorf("Failed to cleanup completed tasks: %v", err)
		} else {
			allResults = append(allResults, completedResult)
		}

		cancelledResult, err := s.CleanupTasks(ctx, model.TaskStatusCancelled, s.config.TaskRetentionDays)
		if err != nil {
			logx.Errorf("Failed to cleanup cancelled tasks: %v", err)
		} else {
			allResults = append(allResults, cancelledResult)
		}
	}

	// 清理指标数据
	if s.config.MetricRetentionDays > 0 {
		taskMetricResult, err := s.CleanupTaskMetrics(ctx, s.config.MetricRetentionDays)
		if err != nil {
			logx.Errorf("Failed to cleanup task metrics: %v", err)
		} else {
			allResults = append(allResults, taskMetricResult)
		}

		callbackMetricResult, err := s.CleanupCallbackMetrics(ctx, s.config.MetricRetentionDays)
		if err != nil {
			logx.Errorf("Failed to cleanup callback metrics: %v", err)
		} else {
			allResults = append(allResults, callbackMetricResult)
		}
	}

	// 更新统计信息
	s.lastCleanupTime = startTime
	s.cleanupResults = allResults

	var totalDeleted int64
	for _, result := range allResults {
		totalDeleted += result.DeletedCount
		s.totalCleanupCount += result.DeletedCount
	}

	duration := time.Since(startTime)
	logx.Infof("Scheduled cleanup completed in %v, total deleted: %d records", duration, totalDeleted)
}

// CleanupExecutionLogs 清理执行日志
func (s *dataCleanupServiceImpl) CleanupExecutionLogs(ctx context.Context, retentionDays int) (*CleanupResult, error) {
	startTime := time.Now()
	result := &CleanupResult{
		StartTime:     startTime,
		TableName:     "execution_logs",
		RetentionDays: retentionDays,
	}

	cutoffTime := time.Now().AddDate(0, 0, -retentionDays)

	deletedCount, err := s.logRepo.DeleteOldLogs(ctx, cutoffTime, s.config.BatchSize)
	if err != nil {
		result.Error = err.Error()
		result.EndTime = time.Now()
		result.Duration = time.Since(startTime)
		return result, err
	}

	result.DeletedCount = deletedCount
	result.EndTime = time.Now()
	result.Duration = time.Since(startTime)

	logx.Infof("Cleaned up %d execution logs older than %d days", deletedCount, retentionDays)
	return result, nil
}

// CleanupTasks 清理任务
func (s *dataCleanupServiceImpl) CleanupTasks(ctx context.Context, status model.TaskStatus, retentionDays int) (*CleanupResult, error) {
	startTime := time.Now()
	result := &CleanupResult{
		StartTime:     startTime,
		TableName:     fmt.Sprintf("tasks_%s", status),
		RetentionDays: retentionDays,
	}

	cutoffTime := time.Now().AddDate(0, 0, -retentionDays)

	deletedCount, err := s.taskRepo.DeleteOldTasks(ctx, status, cutoffTime, s.config.BatchSize)
	if err != nil {
		result.Error = err.Error()
		result.EndTime = time.Now()
		result.Duration = time.Since(startTime)
		return result, err
	}

	result.DeletedCount = deletedCount
	result.EndTime = time.Now()
	result.Duration = time.Since(startTime)

	logx.Infof("Cleaned up %d %s tasks older than %d days", deletedCount, status, retentionDays)
	return result, nil
}

// CleanupTaskMetrics 清理任务指标
func (s *dataCleanupServiceImpl) CleanupTaskMetrics(ctx context.Context, retentionDays int) (*CleanupResult, error) {
	startTime := time.Now()
	result := &CleanupResult{
		StartTime:     startTime,
		TableName:     "task_metrics",
		RetentionDays: retentionDays,
	}

	cutoffTime := time.Now().AddDate(0, 0, -retentionDays)

	deletedCount, err := s.metricRepo.DeleteOldTaskMetrics(ctx, cutoffTime, s.config.BatchSize)
	if err != nil {
		result.Error = err.Error()
		result.EndTime = time.Now()
		result.Duration = time.Since(startTime)
		return result, err
	}

	result.DeletedCount = deletedCount
	result.EndTime = time.Now()
	result.Duration = time.Since(startTime)

	logx.Infof("Cleaned up %d task metrics older than %d days", deletedCount, retentionDays)
	return result, nil
}

// CleanupCallbackMetrics 清理回调指标
func (s *dataCleanupServiceImpl) CleanupCallbackMetrics(ctx context.Context, retentionDays int) (*CleanupResult, error) {
	startTime := time.Now()
	result := &CleanupResult{
		StartTime:     startTime,
		TableName:     "callback_metrics",
		RetentionDays: retentionDays,
	}

	cutoffTime := time.Now().AddDate(0, 0, -retentionDays)

	deletedCount, err := s.metricRepo.DeleteOldCallbackMetrics(ctx, cutoffTime, s.config.BatchSize)
	if err != nil {
		result.Error = err.Error()
		result.EndTime = time.Now()
		result.Duration = time.Since(startTime)
		return result, err
	}

	result.DeletedCount = deletedCount
	result.EndTime = time.Now()
	result.Duration = time.Since(startTime)

	logx.Infof("Cleaned up %d callback metrics older than %d days", deletedCount, retentionDays)
	return result, nil
}

// GetCleanupStats 获取清理统计信息
func (s *dataCleanupServiceImpl) GetCleanupStats(ctx context.Context) (*CleanupStats, error) {
	var nextScheduledTime time.Time
	if s.isRunning && len(s.cron.Entries()) > 0 {
		nextScheduledTime = s.cron.Entries()[0].Next
	}

	status := "stopped"
	if s.isRunning {
		status = "running"
	}

	retentionPolicies := map[string]int{
		"execution_logs":   s.config.LogRetentionDays,
		"completed_tasks":  s.config.TaskRetentionDays,
		"cancelled_tasks":  s.config.TaskRetentionDays,
		"task_metrics":     s.config.MetricRetentionDays,
		"callback_metrics": s.config.MetricRetentionDays,
	}

	return &CleanupStats{
		LastCleanupTime:   s.lastCleanupTime,
		TotalCleanupCount: s.totalCleanupCount,
		CleanupResults:    s.cleanupResults,
		NextScheduledTime: nextScheduledTime,
		CleanupStatus:     status,
		RetentionPolicies: retentionPolicies,
	}, nil
}

// 新增的策略管理方法

// AddCleanupPolicy 添加清理策略
func (s *dataCleanupServiceImpl) AddCleanupPolicy(policy *CleanupPolicy) error {
	if policy.Name == "" {
		return fmt.Errorf("policy name cannot be empty")
	}

	if policy.RetentionDays <= 0 {
		return fmt.Errorf("retention days must be positive")
	}

	if policy.BatchSize <= 0 {
		policy.BatchSize = s.config.BatchSize
	}

	if policy.MaxDuration <= 0 {
		policy.MaxDuration = 30 * time.Minute
	}

	s.cleanupPolicies[policy.Name] = policy
	logx.Infof("Added cleanup policy: %s", policy.Name)

	return nil
}

// RemoveCleanupPolicy 移除清理策略
func (s *dataCleanupServiceImpl) RemoveCleanupPolicy(policyName string) error {
	if _, exists := s.cleanupPolicies[policyName]; !exists {
		return fmt.Errorf("policy %s not found", policyName)
	}

	delete(s.cleanupPolicies, policyName)
	logx.Infof("Removed cleanup policy: %s", policyName)

	return nil
}

// UpdateCleanupPolicy 更新清理策略
func (s *dataCleanupServiceImpl) UpdateCleanupPolicy(policyName string, policy *CleanupPolicy) error {
	if _, exists := s.cleanupPolicies[policyName]; !exists {
		return fmt.Errorf("policy %s not found", policyName)
	}

	policy.Name = policyName
	s.cleanupPolicies[policyName] = policy
	logx.Infof("Updated cleanup policy: %s", policyName)

	return nil
}

// GetCleanupPolicies 获取所有清理策略
func (s *dataCleanupServiceImpl) GetCleanupPolicies() map[string]*CleanupPolicy {
	policies := make(map[string]*CleanupPolicy)
	for name, policy := range s.cleanupPolicies {
		// 深拷贝策略
		policies[name] = &CleanupPolicy{
			Name:          policy.Name,
			TableName:     policy.TableName,
			RetentionDays: policy.RetentionDays,
			BatchSize:     policy.BatchSize,
			Enabled:       policy.Enabled,
			Schedule:      policy.Schedule,
			MaxDuration:   policy.MaxDuration,
			Priority:      policy.Priority,
		}
	}
	return policies
}

// ExecuteCleanupPolicy 执行特定的清理策略
func (s *dataCleanupServiceImpl) ExecuteCleanupPolicy(ctx context.Context, policyName string) (*CleanupResult, error) {
	policy, exists := s.cleanupPolicies[policyName]
	if !exists {
		return nil, fmt.Errorf("policy %s not found", policyName)
	}

	if !policy.Enabled {
		return nil, fmt.Errorf("policy %s is disabled", policyName)
	}

	// 创建带超时的上下文
	timeoutCtx, cancel := context.WithTimeout(ctx, policy.MaxDuration)
	defer cancel()

	var result *CleanupResult
	var err error

	switch policy.Name {
	case "execution_logs":
		result, err = s.CleanupExecutionLogs(timeoutCtx, policy.RetentionDays)
	case "completed_tasks":
		result, err = s.CleanupTasks(timeoutCtx, model.TaskStatusCompleted, policy.RetentionDays)
	case "cancelled_tasks":
		result, err = s.CleanupTasks(timeoutCtx, model.TaskStatusCancelled, policy.RetentionDays)
	case "task_metrics":
		result, err = s.CleanupTaskMetrics(timeoutCtx, policy.RetentionDays)
	case "callback_metrics":
		result, err = s.CleanupCallbackMetrics(timeoutCtx, policy.RetentionDays)
	default:
		return nil, fmt.Errorf("unknown policy type: %s", policy.Name)
	}

	// 发送告警（如果配置了告警处理器）
	if s.alertHandler != nil {
		if err != nil {
			s.alertHandler.SendCleanupAlert(ctx, "cleanup_failed",
				fmt.Sprintf("Cleanup policy %s failed: %v", policyName, err), result)
		} else if result.DeletedCount > 10000 { // 删除记录过多时告警
			s.alertHandler.SendCleanupAlert(ctx, "cleanup_large_deletion",
				fmt.Sprintf("Cleanup policy %s deleted %d records", policyName, result.DeletedCount), result)
		}
	}

	return result, err
}

// SetAlertHandler 设置告警处理器
func (s *dataCleanupServiceImpl) SetAlertHandler(handler AlertHandler) {
	s.alertHandler = handler
}
