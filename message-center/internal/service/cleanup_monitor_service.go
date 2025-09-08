package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// CleanupMonitorService 清理监控服务接口
type CleanupMonitorService interface {
	// 记录清理指标
	RecordCleanupMetrics(dataType string, deletedCount int, duration time.Duration, success bool)

	// 记录清理错误
	RecordCleanupError(dataType string, errorType string, errorMessage string)

	// 获取清理指标快照
	GetCleanupMetricsSnapshot() *CleanupMetricsSnapshot

	// 获取清理健康状态
	GetCleanupHealthStatus() *CleanupHealthStatus

	// 重置清理指标
	ResetCleanupMetrics()

	// 检查清理告警条件
	CheckCleanupAlerts(ctx context.Context) error

	// 启动清理监控
	StartCleanupMonitoring(ctx context.Context, interval time.Duration)

	// 停止清理监控
	StopCleanupMonitoring()
}

// CleanupMetricsSnapshot 清理指标快照
type CleanupMetricsSnapshot struct {
	// 总体统计
	TotalCleanups   int64         `json:"total_cleanups"`
	SuccessfulRuns  int64         `json:"successful_runs"`
	FailedRuns      int64         `json:"failed_runs"`
	TotalDeleted    int64         `json:"total_deleted"`
	AverageDuration time.Duration `json:"average_duration"`
	LastCleanupTime time.Time     `json:"last_cleanup_time"`

	// 按数据类型统计
	DataTypeMetrics map[string]*DataTypeMetrics `json:"data_type_metrics"`

	// 错误统计
	ErrorCounts   map[string]int64 `json:"error_counts"`
	LastError     string           `json:"last_error,omitempty"`
	LastErrorTime time.Time        `json:"last_error_time,omitempty"`

	// 性能指标
	MinDuration time.Duration `json:"min_duration"`
	MaxDuration time.Duration `json:"max_duration"`

	// 时间戳
	Timestamp time.Time `json:"timestamp"`
}

// DataTypeMetrics 数据类型指标
type DataTypeMetrics struct {
	DataType        string        `json:"data_type"`
	TotalRuns       int64         `json:"total_runs"`
	SuccessfulRuns  int64         `json:"successful_runs"`
	FailedRuns      int64         `json:"failed_runs"`
	TotalDeleted    int64         `json:"total_deleted"`
	AverageDuration time.Duration `json:"average_duration"`
	LastRunTime     time.Time     `json:"last_run_time"`
	LastRunSuccess  bool          `json:"last_run_success"`
}

// CleanupHealthStatus 清理健康状态
type CleanupHealthStatus struct {
	Status          string            `json:"status"` // healthy, degraded, unhealthy
	Message         string            `json:"message"`
	LastCleanupTime time.Time         `json:"last_cleanup_time"`
	FailureRate     float64           `json:"failure_rate"`
	DataTypeStatus  map[string]string `json:"data_type_status"`
	Recommendations []string          `json:"recommendations,omitempty"`
	CheckTime       time.Time         `json:"check_time"`
}

// DefaultCleanupMonitorService 默认清理监控服务实现
type DefaultCleanupMonitorService struct {
	mu             sync.RWMutex
	metrics        *CleanupMetricsSnapshot
	alertService   AlertService
	monitorService MonitorService

	// 监控控制
	stopChan     chan struct{}
	isMonitoring bool
}

// NewCleanupMonitorService 创建清理监控服务
func NewCleanupMonitorService(alertService AlertService, monitorService MonitorService) CleanupMonitorService {
	return &DefaultCleanupMonitorService{
		metrics: &CleanupMetricsSnapshot{
			DataTypeMetrics: make(map[string]*DataTypeMetrics),
			ErrorCounts:     make(map[string]int64),
			Timestamp:       time.Now(),
		},
		alertService:   alertService,
		monitorService: monitorService,
		stopChan:       make(chan struct{}),
	}
}

// RecordCleanupMetrics 记录清理指标
func (s *DefaultCleanupMonitorService) RecordCleanupMetrics(dataType string, deletedCount int, duration time.Duration, success bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()

	// 更新总体统计
	s.metrics.TotalCleanups++
	s.metrics.TotalDeleted += int64(deletedCount)
	s.metrics.LastCleanupTime = now

	if success {
		s.metrics.SuccessfulRuns++
	} else {
		s.metrics.FailedRuns++
	}

	// 更新平均持续时间
	if s.metrics.TotalCleanups == 1 {
		s.metrics.AverageDuration = duration
		s.metrics.MinDuration = duration
		s.metrics.MaxDuration = duration
	} else {
		// 计算新的平均值
		totalDuration := s.metrics.AverageDuration*time.Duration(s.metrics.TotalCleanups-1) + duration
		s.metrics.AverageDuration = totalDuration / time.Duration(s.metrics.TotalCleanups)

		// 更新最小最大值
		if duration < s.metrics.MinDuration {
			s.metrics.MinDuration = duration
		}
		if duration > s.metrics.MaxDuration {
			s.metrics.MaxDuration = duration
		}
	}

	// 更新数据类型统计
	if s.metrics.DataTypeMetrics[dataType] == nil {
		s.metrics.DataTypeMetrics[dataType] = &DataTypeMetrics{
			DataType: dataType,
		}
	}

	dtMetrics := s.metrics.DataTypeMetrics[dataType]
	dtMetrics.TotalRuns++
	dtMetrics.TotalDeleted += int64(deletedCount)
	dtMetrics.LastRunTime = now
	dtMetrics.LastRunSuccess = success

	if success {
		dtMetrics.SuccessfulRuns++
	} else {
		dtMetrics.FailedRuns++
	}

	// 更新数据类型平均持续时间
	if dtMetrics.TotalRuns == 1 {
		dtMetrics.AverageDuration = duration
	} else {
		totalDuration := dtMetrics.AverageDuration*time.Duration(dtMetrics.TotalRuns-1) + duration
		dtMetrics.AverageDuration = totalDuration / time.Duration(dtMetrics.TotalRuns)
	}

	s.metrics.Timestamp = now

	logx.Infof("cleanup metrics recorded: data_type=%s, deleted=%d, duration=%v, success=%v",
		dataType, deletedCount, duration, success)
}

// RecordCleanupError 记录清理错误
func (s *DefaultCleanupMonitorService) RecordCleanupError(dataType string, errorType string, errorMessage string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()

	// 更新错误统计
	s.metrics.ErrorCounts[errorType]++
	s.metrics.LastError = errorMessage
	s.metrics.LastErrorTime = now
	s.metrics.Timestamp = now

	logx.Errorf("cleanup error recorded: data_type=%s, error_type=%s, message=%s",
		dataType, errorType, errorMessage)
}

// GetCleanupMetricsSnapshot 获取清理指标快照
func (s *DefaultCleanupMonitorService) GetCleanupMetricsSnapshot() *CleanupMetricsSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// 深拷贝指标数据
	snapshot := &CleanupMetricsSnapshot{
		TotalCleanups:   s.metrics.TotalCleanups,
		SuccessfulRuns:  s.metrics.SuccessfulRuns,
		FailedRuns:      s.metrics.FailedRuns,
		TotalDeleted:    s.metrics.TotalDeleted,
		AverageDuration: s.metrics.AverageDuration,
		LastCleanupTime: s.metrics.LastCleanupTime,
		DataTypeMetrics: make(map[string]*DataTypeMetrics),
		ErrorCounts:     make(map[string]int64),
		LastError:       s.metrics.LastError,
		LastErrorTime:   s.metrics.LastErrorTime,
		MinDuration:     s.metrics.MinDuration,
		MaxDuration:     s.metrics.MaxDuration,
		Timestamp:       s.metrics.Timestamp,
	}

	// 拷贝数据类型指标
	for k, v := range s.metrics.DataTypeMetrics {
		snapshot.DataTypeMetrics[k] = &DataTypeMetrics{
			DataType:        v.DataType,
			TotalRuns:       v.TotalRuns,
			SuccessfulRuns:  v.SuccessfulRuns,
			FailedRuns:      v.FailedRuns,
			TotalDeleted:    v.TotalDeleted,
			AverageDuration: v.AverageDuration,
			LastRunTime:     v.LastRunTime,
			LastRunSuccess:  v.LastRunSuccess,
		}
	}

	// 拷贝错误统计
	for k, v := range s.metrics.ErrorCounts {
		snapshot.ErrorCounts[k] = v
	}

	return snapshot
}

// GetCleanupHealthStatus 获取清理健康状态
func (s *DefaultCleanupMonitorService) GetCleanupHealthStatus() *CleanupHealthStatus {
	snapshot := s.GetCleanupMetricsSnapshot()

	status := &CleanupHealthStatus{
		LastCleanupTime: snapshot.LastCleanupTime,
		DataTypeStatus:  make(map[string]string),
		CheckTime:       time.Now(),
	}

	// 计算总体失败率
	if snapshot.TotalCleanups > 0 {
		status.FailureRate = float64(snapshot.FailedRuns) / float64(snapshot.TotalCleanups)
	}

	// 评估总体健康状态
	if snapshot.TotalCleanups == 0 {
		status.Status = "unknown"
		status.Message = "No cleanup operations recorded"
	} else if status.FailureRate == 0 {
		status.Status = "healthy"
		status.Message = "All cleanup operations successful"
	} else if status.FailureRate <= 0.1 { // 10%失败率以下
		status.Status = "healthy"
		status.Message = fmt.Sprintf("Low failure rate: %.1f%%", status.FailureRate*100)
	} else if status.FailureRate <= 0.5 { // 50%失败率以下
		status.Status = "degraded"
		status.Message = fmt.Sprintf("Moderate failure rate: %.1f%%", status.FailureRate*100)
		status.Recommendations = append(status.Recommendations, "Monitor cleanup operations closely")
	} else {
		status.Status = "unhealthy"
		status.Message = fmt.Sprintf("High failure rate: %.1f%%", status.FailureRate*100)
		status.Recommendations = append(status.Recommendations, "Investigate cleanup failures immediately")
	}

	// 评估各数据类型状态
	for dataType, metrics := range snapshot.DataTypeMetrics {
		var dtFailureRate float64
		if metrics.TotalRuns > 0 {
			dtFailureRate = float64(metrics.FailedRuns) / float64(metrics.TotalRuns)
		}

		if dtFailureRate == 0 {
			status.DataTypeStatus[dataType] = "healthy"
		} else if dtFailureRate <= 0.2 {
			status.DataTypeStatus[dataType] = "degraded"
		} else {
			status.DataTypeStatus[dataType] = "unhealthy"
		}
	}

	// 检查是否有长时间未清理的情况
	if !snapshot.LastCleanupTime.IsZero() {
		timeSinceLastCleanup := time.Since(snapshot.LastCleanupTime)
		if timeSinceLastCleanup > 48*time.Hour { // 超过48小时未清理
			status.Status = "degraded"
			status.Message = fmt.Sprintf("No cleanup for %v", timeSinceLastCleanup.Truncate(time.Hour))
			status.Recommendations = append(status.Recommendations, "Check cleanup scheduler")
		}
	}

	return status
}

// ResetCleanupMetrics 重置清理指标
func (s *DefaultCleanupMonitorService) ResetCleanupMetrics() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.metrics = &CleanupMetricsSnapshot{
		DataTypeMetrics: make(map[string]*DataTypeMetrics),
		ErrorCounts:     make(map[string]int64),
		Timestamp:       time.Now(),
	}

	logx.Info("cleanup metrics reset")
}

// CheckCleanupAlerts 检查清理告警条件
func (s *DefaultCleanupMonitorService) CheckCleanupAlerts(ctx context.Context) error {
	healthStatus := s.GetCleanupHealthStatus()

	// 检查总体健康状态
	if healthStatus.Status == "unhealthy" {
		err := s.alertService.TriggerAlert(ctx, &AlertRequest{
			Level:   "critical",
			Title:   "数据清理系统异常",
			Message: fmt.Sprintf("清理系统健康状态异常: %s", healthStatus.Message),
			Metadata: map[string]interface{}{
				"failure_rate":      healthStatus.FailureRate,
				"last_cleanup_time": healthStatus.LastCleanupTime,
				"status":            healthStatus.Status,
			},
		})
		if err != nil {
			return fmt.Errorf("trigger cleanup alert failed: %w", err)
		}
	} else if healthStatus.Status == "degraded" {
		err := s.alertService.TriggerAlert(ctx, &AlertRequest{
			Level:   "warning",
			Title:   "数据清理系统性能下降",
			Message: fmt.Sprintf("清理系统性能下降: %s", healthStatus.Message),
			Metadata: map[string]interface{}{
				"failure_rate":      healthStatus.FailureRate,
				"last_cleanup_time": healthStatus.LastCleanupTime,
				"status":            healthStatus.Status,
			},
		})
		if err != nil {
			return fmt.Errorf("trigger cleanup alert failed: %w", err)
		}
	}

	// 检查各数据类型状态
	for dataType, status := range healthStatus.DataTypeStatus {
		if status == "unhealthy" {
			err := s.alertService.TriggerAlert(ctx, &AlertRequest{
				Level:   "warning",
				Title:   "数据类型清理异常",
				Message: fmt.Sprintf("数据类型 %s 清理异常", dataType),
				Metadata: map[string]interface{}{
					"data_type": dataType,
					"status":    status,
				},
			})
			if err != nil {
				return fmt.Errorf("trigger data type cleanup alert failed: %w", err)
			}
		}
	}

	return nil
}

// StartCleanupMonitoring 启动清理监控
func (s *DefaultCleanupMonitorService) StartCleanupMonitoring(ctx context.Context, interval time.Duration) {
	if s.isMonitoring {
		logx.Info("cleanup monitoring is already running")
		return
	}

	s.isMonitoring = true

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		logx.Infof("cleanup monitoring started with interval: %v", interval)

		for {
			select {
			case <-ctx.Done():
				s.isMonitoring = false
				logx.Info("cleanup monitoring stopped due to context cancellation")
				return
			case <-s.stopChan:
				s.isMonitoring = false
				logx.Info("cleanup monitoring stopped")
				return
			case <-ticker.C:
				if err := s.CheckCleanupAlerts(ctx); err != nil {
					logx.Errorf("check cleanup alerts failed: %v", err)
				}

				// 记录监控指标到主监控系统
				if s.monitorService != nil {
					snapshot := s.GetCleanupMetricsSnapshot()
					s.monitorService.RecordError("cleanup_monitoring", "system",
						fmt.Sprintf("total_cleanups=%d, success_rate=%.2f",
							snapshot.TotalCleanups,
							float64(snapshot.SuccessfulRuns)/float64(snapshot.TotalCleanups)))
				}
			}
		}
	}()
}

// StopCleanupMonitoring 停止清理监控
func (s *DefaultCleanupMonitorService) StopCleanupMonitoring() {
	if !s.isMonitoring {
		logx.Info("cleanup monitoring is not running")
		return
	}

	close(s.stopChan)
	s.stopChan = make(chan struct{}) // 重新创建channel以便下次使用
}
