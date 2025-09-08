package scheduler

import (
	"context"
	"sync"
	"time"

	"task-center/internal/config"

	"github.com/zeromicro/go-zero/core/logx"
)

// BackgroundService 后台服务接口
type BackgroundService interface {
	Start(ctx context.Context) error
	Stop() error
	IsRunning() bool
}

// backgroundServiceImpl 后台服务实现
type backgroundServiceImpl struct {
	retryScheduler RetryScheduler
	config         config.Config

	// 控制字段
	ctx     context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
	running bool
	mu      sync.RWMutex
}

// NewBackgroundService 创建后台服务
func NewBackgroundService(retryScheduler RetryScheduler, config config.Config) BackgroundService {
	return &backgroundServiceImpl{
		retryScheduler: retryScheduler,
		config:         config,
	}
}

// Start 启动后台服务
func (s *backgroundServiceImpl) Start(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return nil // 已经在运行
	}

	s.ctx, s.cancel = context.WithCancel(ctx)
	s.running = true

	// 启动重试任务处理器
	s.wg.Add(1)
	go s.runRetryProcessor()

	// 启动待处理任务检查器
	s.wg.Add(1)
	go s.runPendingTaskChecker()

	// 启动任务状态监控器
	s.wg.Add(1)
	go s.runTaskStatusMonitor()

	logx.Info("Background service started successfully")
	return nil
}

// Stop 停止后台服务
func (s *backgroundServiceImpl) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return nil // 已经停止
	}

	// 取消上下文
	if s.cancel != nil {
		s.cancel()
	}

	// 等待所有goroutine结束
	s.wg.Wait()
	s.running = false

	logx.Info("Background service stopped successfully")
	return nil
}

// IsRunning 检查服务是否在运行
func (s *backgroundServiceImpl) IsRunning() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.running
}

// runRetryProcessor 运行重试处理器
func (s *backgroundServiceImpl) runRetryProcessor() {
	defer s.wg.Done()

	// 重试处理间隔，默认5分钟
	interval := 5 * time.Minute
	if s.config.Scheduler.RetryInterval > 0 {
		interval = time.Duration(s.config.Scheduler.RetryInterval) * time.Second
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	logx.Infof("Retry processor started with interval: %v", interval)

	for {
		select {
		case <-s.ctx.Done():
			logx.Info("Retry processor stopped")
			return
		case <-ticker.C:
			s.processRetryTasks()
		}
	}
}

// runPendingTaskChecker 运行待处理任务检查器
func (s *backgroundServiceImpl) runPendingTaskChecker() {
	defer s.wg.Done()

	// 检查间隔，默认1分钟
	interval := 1 * time.Minute
	if s.config.Scheduler.CheckInterval > 0 {
		interval = time.Duration(s.config.Scheduler.CheckInterval) * time.Second
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	logx.Infof("Pending task checker started with interval: %v", interval)

	for {
		select {
		case <-s.ctx.Done():
			logx.Info("Pending task checker stopped")
			return
		case <-ticker.C:
			s.processPendingTasks()
		}
	}
}

// runTaskStatusMonitor 运行任务状态监控器
func (s *backgroundServiceImpl) runTaskStatusMonitor() {
	defer s.wg.Done()

	// 监控间隔，默认10分钟
	interval := 10 * time.Minute
	if s.config.Scheduler.MonitorInterval > 0 {
		interval = time.Duration(s.config.Scheduler.MonitorInterval) * time.Second
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	logx.Infof("Task status monitor started with interval: %v", interval)

	for {
		select {
		case <-s.ctx.Done():
			logx.Info("Task status monitor stopped")
			return
		case <-ticker.C:
			s.monitorTaskStatus()
		}
	}
}

// processRetryTasks 处理重试任务
func (s *backgroundServiceImpl) processRetryTasks() {
	ctx, cancel := context.WithTimeout(s.ctx, 30*time.Second)
	defer cancel()

	if err := s.retryScheduler.ProcessFailedTasks(ctx); err != nil {
		logx.Errorf("Failed to process retry tasks: %v", err)
	}
}

// processPendingTasks 处理待处理任务
func (s *backgroundServiceImpl) processPendingTasks() {
	ctx, cancel := context.WithTimeout(s.ctx, 30*time.Second)
	defer cancel()

	if err := s.retryScheduler.ProcessPendingTasks(ctx); err != nil {
		logx.Errorf("Failed to process pending tasks: %v", err)
	}
}

// monitorTaskStatus 监控任务状态
func (s *backgroundServiceImpl) monitorTaskStatus() {
	_, cancel := context.WithTimeout(s.ctx, 30*time.Second)
	defer cancel()

	// 这里可以添加任务状态监控逻辑
	// 比如检查长时间运行的任务、异常状态的任务等
	logx.Debug("Task status monitoring completed")
}

// SchedulerConfig 调度器配置
type SchedulerConfig struct {
	RetryInterval   int `json:"retry_interval"`   // 重试处理间隔（秒）
	CheckInterval   int `json:"check_interval"`   // 待处理任务检查间隔（秒）
	MonitorInterval int `json:"monitor_interval"` // 状态监控间隔（秒）
	MaxConcurrency  int `json:"max_concurrency"`  // 最大并发数
}

// DefaultSchedulerConfig 默认调度器配置
func DefaultSchedulerConfig() SchedulerConfig {
	return SchedulerConfig{
		RetryInterval:   300, // 5分钟
		CheckInterval:   60,  // 1分钟
		MonitorInterval: 600, // 10分钟
		MaxConcurrency:  10,  // 最大10个并发任务
	}
}

// TaskScheduler 任务调度器
type TaskScheduler struct {
	retryScheduler    RetryScheduler
	backgroundService BackgroundService
	statusManager     *TaskStatusManager
}

// NewTaskScheduler 创建任务调度器
func NewTaskScheduler(
	retryScheduler RetryScheduler,
	backgroundService BackgroundService,
	statusManager *TaskStatusManager,
) *TaskScheduler {
	return &TaskScheduler{
		retryScheduler:    retryScheduler,
		backgroundService: backgroundService,
		statusManager:     statusManager,
	}
}

// Start 启动调度器
func (ts *TaskScheduler) Start(ctx context.Context) error {
	return ts.backgroundService.Start(ctx)
}

// Stop 停止调度器
func (ts *TaskScheduler) Stop() error {
	return ts.backgroundService.Stop()
}

// IsRunning 检查调度器是否在运行
func (ts *TaskScheduler) IsRunning() bool {
	return ts.backgroundService.IsRunning()
}

// ScheduleTask 调度单个任务
func (ts *TaskScheduler) ScheduleTask(ctx context.Context, taskID string) error {
	// 这里可以添加单个任务的调度逻辑
	logx.Infof("Scheduling task: %s", taskID)
	return nil
}

// GetRetryScheduler 获取重试调度器
func (ts *TaskScheduler) GetRetryScheduler() RetryScheduler {
	return ts.retryScheduler
}

// GetStatusManager 获取状态管理器
func (ts *TaskScheduler) GetStatusManager() *TaskStatusManager {
	return ts.statusManager
}
