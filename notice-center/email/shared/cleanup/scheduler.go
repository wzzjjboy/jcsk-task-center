package cleanup

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// CleanupScheduler 清理任务调度器
type CleanupScheduler struct {
	service    *CleanupService
	config     *CleanupConfig
	ticker     *time.Ticker
	stopCh     chan struct{}
	running    bool
	mutex      sync.RWMutex
	logger     logx.Logger
	lastResult *CleanupResult
}

// NewCleanupScheduler 创建清理任务调度器
func NewCleanupScheduler(service *CleanupService, config *CleanupConfig) *CleanupScheduler {
	return &CleanupScheduler{
		service: service,
		config:  config,
		stopCh:  make(chan struct{}),
		logger:  logx.WithContext(context.Background()),
	}
}

// Start 启动调度器
func (cs *CleanupScheduler) Start() error {
	cs.mutex.Lock()
	defer cs.mutex.Unlock()

	if cs.running {
		return nil
	}

	if !cs.config.AutoCleanupEnabled {
		cs.logger.Info("Auto cleanup is disabled")
		return nil
	}

	interval := time.Duration(cs.config.CleanupIntervalHours) * time.Hour
	cs.ticker = time.NewTicker(interval)
	cs.running = true

	cs.logger.Infof("Starting cleanup scheduler with interval: %v", interval)

	// 启动后台goroutine
	go cs.run()

	return nil
}

// Stop 停止调度器
func (cs *CleanupScheduler) Stop() {
	cs.mutex.Lock()
	defer cs.mutex.Unlock()

	if !cs.running {
		return
	}

	cs.logger.Info("Stopping cleanup scheduler")

	close(cs.stopCh)
	if cs.ticker != nil {
		cs.ticker.Stop()
	}
	cs.running = false
}

// IsRunning 检查调度器是否运行中
func (cs *CleanupScheduler) IsRunning() bool {
	cs.mutex.RLock()
	defer cs.mutex.RUnlock()
	return cs.running
}

// GetLastResult 获取最后一次清理结果
func (cs *CleanupScheduler) GetLastResult() *CleanupResult {
	cs.mutex.RLock()
	defer cs.mutex.RUnlock()
	return cs.lastResult
}

// UpdateConfig 更新配置
func (cs *CleanupScheduler) UpdateConfig(config *CleanupConfig) {
	cs.mutex.Lock()
	defer cs.mutex.Unlock()

	cs.config = config

	// 如果调度器正在运行，重启以应用新配置
	if cs.running {
		cs.logger.Info("Restarting scheduler with new config")
		cs.stop()  // 内部停止，不加锁
		cs.start() // 内部启动，不加锁
	}
}

// RunOnce 手动执行一次清理
func (cs *CleanupScheduler) RunOnce() (*CleanupResult, error) {
	cs.logger.Info("Manual cleanup triggered")

	ctx := context.Background()
	result, err := cs.service.FullCleanup(ctx, cs.config)
	if err != nil {
		cs.logger.Errorf("Manual cleanup failed: %v", err)
		return nil, err
	}

	cs.mutex.Lock()
	cs.lastResult = result
	cs.mutex.Unlock()

	cs.logger.Infof("Manual cleanup completed: %+v", result)
	return result, nil
}

// run 运行调度器主循环
func (cs *CleanupScheduler) run() {
	cs.logger.Info("Cleanup scheduler started")

	// 启动时执行一次清理
	cs.executeCleanup()

	for {
		select {
		case <-cs.ticker.C:
			cs.executeCleanup()
		case <-cs.stopCh:
			cs.logger.Info("Cleanup scheduler stopped")
			return
		}
	}
}

// executeCleanup 执行清理任务
func (cs *CleanupScheduler) executeCleanup() {
	cs.logger.Info("Scheduled cleanup started")

	ctx := context.Background()
	result, err := cs.service.FullCleanup(ctx, cs.config)
	if err != nil {
		cs.logger.Errorf("Scheduled cleanup failed: %v", err)
		return
	}

	cs.mutex.Lock()
	cs.lastResult = result
	cs.mutex.Unlock()

	cs.logger.Infof("Scheduled cleanup completed: %+v", result)
}

// start 内部启动方法（不加锁）
func (cs *CleanupScheduler) start() {
	if cs.running {
		return
	}

	if !cs.config.AutoCleanupEnabled {
		cs.logger.Info("Auto cleanup is disabled")
		return
	}

	interval := time.Duration(cs.config.CleanupIntervalHours) * time.Hour
	cs.ticker = time.NewTicker(interval)
	cs.running = true

	cs.logger.Infof("Starting cleanup scheduler with interval: %v", interval)

	// 启动后台goroutine
	go cs.run()
}

// stop 内部停止方法（不加锁）
func (cs *CleanupScheduler) stop() {
	if !cs.running {
		return
	}

	cs.logger.Info("Stopping cleanup scheduler")

	close(cs.stopCh)
	if cs.ticker != nil {
		cs.ticker.Stop()
	}
	cs.running = false

	// 重新创建stopCh以便重启
	cs.stopCh = make(chan struct{})
}

// CleanupManager 清理管理器
type CleanupManager struct {
	service   *CleanupService
	scheduler *CleanupScheduler
	config    *CleanupConfig
	logger    logx.Logger
}

// NewCleanupManager 创建清理管理器
func NewCleanupManager(service *CleanupService) *CleanupManager {
	config := DefaultCleanupConfig()
	scheduler := NewCleanupScheduler(service, config)

	return &CleanupManager{
		service:   service,
		scheduler: scheduler,
		config:    config,
		logger:    logx.WithContext(context.Background()),
	}
}

// Start 启动清理管理器
func (cm *CleanupManager) Start() error {
	cm.logger.Info("Starting cleanup manager")
	return cm.scheduler.Start()
}

// Stop 停止清理管理器
func (cm *CleanupManager) Stop() {
	cm.logger.Info("Stopping cleanup manager")
	cm.scheduler.Stop()
}

// GetConfig 获取配置
func (cm *CleanupManager) GetConfig() *CleanupConfig {
	return cm.config
}

// UpdateConfig 更新配置
func (cm *CleanupManager) UpdateConfig(config *CleanupConfig) {
	cm.config = config
	cm.scheduler.UpdateConfig(config)
	cm.logger.Infof("Cleanup config updated: %+v", config)
}

// GetStatus 获取状态
func (cm *CleanupManager) GetStatus() map[string]interface{} {
	status := map[string]interface{}{
		"running":     cm.scheduler.IsRunning(),
		"config":      cm.config,
		"last_result": cm.scheduler.GetLastResult(),
	}

	return status
}

// RunCleanup 手动执行清理
func (cm *CleanupManager) RunCleanup() (*CleanupResult, error) {
	return cm.scheduler.RunOnce()
}

// GetStats 获取统计信息
func (cm *CleanupManager) GetStats(ctx context.Context) (map[string]interface{}, error) {
	return cm.service.GetCleanupStats(ctx)
}

// CleanupTasks 清理任务
func (cm *CleanupManager) CleanupTasks(ctx context.Context) (*CleanupResult, error) {
	return cm.service.CleanupTasks(ctx, cm.config)
}

// CleanupAccounts 清理账号
func (cm *CleanupManager) CleanupAccounts(ctx context.Context, inactiveDays int) (*CleanupResult, error) {
	return cm.service.CleanupInactiveAccounts(ctx, inactiveDays)
}

// CleanupRules 清理规则
func (cm *CleanupManager) CleanupRules(ctx context.Context, disabledDays int) (*CleanupResult, error) {
	return cm.service.CleanupDisabledRules(ctx, disabledDays)
}

// ExportData 导出数据
func (cm *CleanupManager) ExportData(ctx context.Context, exportType string, startTime, endTime time.Time) ([]byte, error) {
	switch exportType {
	case "tasks":
		return cm.exportTasks(ctx, startTime, endTime)
	case "accounts":
		return cm.exportAccounts(ctx)
	case "rules":
		return cm.exportRules(ctx)
	default:
		return nil, fmt.Errorf("unsupported export type: %s", exportType)
	}
}

// exportTasks 导出任务数据
func (cm *CleanupManager) exportTasks(ctx context.Context, startTime, endTime time.Time) ([]byte, error) {
	// 查询指定时间范围内的任务
	tasks, err := cm.service.emailTasksModel.FindTasksInTimeRange(ctx, startTime, endTime, 10000)
	if err != nil {
		return nil, fmt.Errorf("failed to find tasks: %w", err)
	}

	// 转换为JSON格式
	data, err := json.Marshal(tasks)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal tasks: %w", err)
	}

	return data, nil
}

// exportAccounts 导出账号数据
func (cm *CleanupManager) exportAccounts(ctx context.Context) ([]byte, error) {
	// TODO: 实现账号数据导出
	// 需要在模型中添加FindAll方法
	return []byte(`{"message": "Account export not implemented yet"}`), nil
}

// exportRules 导出规则数据
func (cm *CleanupManager) exportRules(ctx context.Context) ([]byte, error) {
	// TODO: 实现规则数据导出
	// 需要在模型中添加FindAll方法
	return []byte(`{"message": "Rules export not implemented yet"}`), nil
}
