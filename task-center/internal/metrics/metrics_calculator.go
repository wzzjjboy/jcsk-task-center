package metrics

import (
	"context"
	"fmt"
	"runtime"
	"sort"
	"sync"
	"time"

	"task-center/internal/repository"

	"github.com/zeromicro/go-zero/core/logx"
)

// MetricsCalculator 指标计算器
type MetricsCalculator struct {
	taskRepo     repository.TaskRepository
	logRepo      repository.ExecutionLogRepository
	metricRepo   repository.MetricRepository
	windowSize   time.Duration
	mu           sync.RWMutex
	cache        *MetricsCache
	dbConnector  DBConnector  // 数据库连接器接口
	redisChecker RedisChecker // Redis检查器接口
}

// DBConnector 数据库连接器接口
type DBConnector interface {
	GetStats() (active, idle int64)
}

// RedisChecker Redis检查器接口
type RedisChecker interface {
	IsConnected(ctx context.Context) bool
}

// MetricsCache 指标缓存
type MetricsCache struct {
	businessMetrics *BusinessMetrics
	callbackMetrics *CallbackMetrics
	systemMetrics   *SystemMetrics
	lastUpdate      time.Time
	cacheTTL        time.Duration
	mu              sync.RWMutex
}

// NewMetricsCalculator 创建指标计算器
func NewMetricsCalculator(
	taskRepo repository.TaskRepository,
	logRepo repository.ExecutionLogRepository,
	metricRepo repository.MetricRepository,
	windowSize time.Duration,
) *MetricsCalculator {
	return &MetricsCalculator{
		taskRepo:   taskRepo,
		logRepo:    logRepo,
		metricRepo: metricRepo,
		windowSize: windowSize,
		cache: &MetricsCache{
			cacheTTL: 30 * time.Second, // 缓存30秒
		},
	}
}

// NewMetricsCalculatorWithConnectors 创建带连接器的指标计算器
func NewMetricsCalculatorWithConnectors(
	taskRepo repository.TaskRepository,
	logRepo repository.ExecutionLogRepository,
	metricRepo repository.MetricRepository,
	windowSize time.Duration,
	dbConnector DBConnector,
	redisChecker RedisChecker,
) *MetricsCalculator {
	return &MetricsCalculator{
		taskRepo:     taskRepo,
		logRepo:      logRepo,
		metricRepo:   metricRepo,
		windowSize:   windowSize,
		dbConnector:  dbConnector,
		redisChecker: redisChecker,
		cache: &MetricsCache{
			cacheTTL: 30 * time.Second, // 缓存30秒
		},
	}
}

// CalculateBusinessMetrics 计算业务指标
func (c *MetricsCalculator) CalculateBusinessMetrics(ctx context.Context) (*BusinessMetrics, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// 检查缓存
	if cached := c.cache.getBusinessMetrics(); cached != nil {
		return cached, nil
	}

	now := time.Now()
	windowStart := now.Add(-c.windowSize)

	// 获取任务统计
	taskStats, err := c.taskRepo.GetTaskStatsByTimeRange(ctx, windowStart, now)
	if err != nil {
		return nil, fmt.Errorf("failed to get task stats: %w", err)
	}

	// 计算成功率和失败率
	totalTasks := taskStats.Completed + taskStats.Failed
	var successRate, failureRate float64
	if totalTasks > 0 {
		successRate = float64(taskStats.Completed) / float64(totalTasks)
		failureRate = float64(taskStats.Failed) / float64(totalTasks)
	}

	// 计算平均执行时间
	avgDuration, err := c.logRepo.GetAverageExecutionDuration(ctx, windowStart, now)
	if err != nil {
		logx.Errorf("Failed to get average execution duration: %v", err)
		avgDuration = 0
	}

	metrics := &BusinessMetrics{
		TotalTasks:     taskStats.Total,
		PendingTasks:   taskStats.Pending,
		RunningTasks:   taskStats.Running,
		CompletedTasks: taskStats.Completed,
		FailedTasks:    taskStats.Failed,
		CancelledTasks: taskStats.Cancelled,
		SuccessRate:    successRate,
		FailureRate:    failureRate,
		AvgDuration:    avgDuration,
		Timestamp:      now,
	}

	// 更新缓存
	c.cache.setBusinessMetrics(metrics)

	return metrics, nil
}

// CalculateCallbackMetrics 计算回调指标
func (c *MetricsCalculator) CalculateCallbackMetrics(ctx context.Context) (*CallbackMetrics, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// 检查缓存
	if cached := c.cache.getCallbackMetrics(); cached != nil {
		return cached, nil
	}

	now := time.Now()
	windowStart := now.Add(-c.windowSize)

	// 获取回调统计数据
	callbackStats, err := c.logRepo.GetCallbackStatsByTimeRange(ctx, windowStart, now)
	if err != nil {
		return nil, fmt.Errorf("failed to get callback stats: %w", err)
	}

	// 获取响应时间分位数
	durations, err := c.logRepo.GetCallbackDurations(ctx, windowStart, now)
	if err != nil {
		logx.Errorf("Failed to get callback durations: %v", err)
		durations = []float64{}
	}

	percentiles := calculatePercentiles(durations, []float64{0.5, 0.95, 0.99})

	metrics := &CallbackMetrics{
		TotalRequests:   callbackStats.Total,
		SuccessRequests: callbackStats.Success,
		TimeoutRequests: callbackStats.Timeout,
		ErrorRequests:   callbackStats.Error,
		AvgDuration:     callbackStats.AvgDuration,
		P50Duration:     percentiles[0.5],
		P95Duration:     percentiles[0.95],
		P99Duration:     percentiles[0.99],
		Timestamp:       now,
	}

	// 更新缓存
	c.cache.setCallbackMetrics(metrics)

	return metrics, nil
}

// CalculateSystemMetrics 计算系统指标
func (c *MetricsCalculator) CalculateSystemMetrics(ctx context.Context) (*SystemMetrics, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// 检查缓存
	if cached := c.cache.getSystemMetrics(); cached != nil {
		return cached, nil
	}

	// 获取内存统计
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	// 计算内存使用率（MB）
	memoryUsage := float64(m.Alloc) / 1024 / 1024

	// 获取Goroutine数量
	goroutineCount := int64(runtime.NumGoroutine())

	// 获取数据库连接状态
	var dbConnActive, dbConnIdle int64
	if c.dbConnector != nil {
		dbConnActive, dbConnIdle = c.dbConnector.GetStats()
	}

	// 检查Redis连接状态
	redisConnected := true
	if c.redisChecker != nil {
		redisConnected = c.redisChecker.IsConnected(ctx)
	}

	// CPU使用率需要额外的监控实现，这里暂时设为0
	cpuUsage := c.getCPUUsage()

	metrics := &SystemMetrics{
		CPUUsage:       cpuUsage,
		MemoryUsage:    memoryUsage,
		GoroutineCount: goroutineCount,
		DBConnActive:   dbConnActive,
		DBConnIdle:     dbConnIdle,
		RedisConnected: redisConnected,
		Timestamp:      time.Now(),
	}

	// 更新缓存
	c.cache.setSystemMetrics(metrics)

	return metrics, nil
}

// getCPUUsage 获取CPU使用率（简化实现）
func (c *MetricsCalculator) getCPUUsage() float64 {
	// 这里可以实现更复杂的CPU监控逻辑
	// 暂时返回0，实际项目中可以使用第三方库如gopsutil
	return 0.0
}

// calculatePercentiles 计算分位数
func calculatePercentiles(values []float64, percentiles []float64) map[float64]float64 {
	result := make(map[float64]float64)

	if len(values) == 0 {
		for _, p := range percentiles {
			result[p] = 0
		}
		return result
	}

	// 排序
	sort.Float64s(values)

	for _, p := range percentiles {
		if p < 0 || p > 1 {
			result[p] = 0
			continue
		}

		if p == 0 {
			result[p] = values[0]
			continue
		}

		if p == 1 {
			result[p] = values[len(values)-1]
			continue
		}

		// 计算分位数位置
		pos := p * float64(len(values)-1)
		lower := int(pos)
		upper := lower + 1

		if upper >= len(values) {
			result[p] = values[len(values)-1]
			continue
		}

		// 线性插值
		weight := pos - float64(lower)
		result[p] = values[lower]*(1-weight) + values[upper]*weight
	}

	return result
}

// getBusinessMetrics 获取缓存的业务指标
func (c *MetricsCache) getBusinessMetrics() *BusinessMetrics {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.businessMetrics == nil || time.Since(c.lastUpdate) > c.cacheTTL {
		return nil
	}

	return c.businessMetrics
}

// setBusinessMetrics 设置业务指标缓存
func (c *MetricsCache) setBusinessMetrics(metrics *BusinessMetrics) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.businessMetrics = metrics
	c.lastUpdate = time.Now()
}

// getCallbackMetrics 获取缓存的回调指标
func (c *MetricsCache) getCallbackMetrics() *CallbackMetrics {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.callbackMetrics == nil || time.Since(c.lastUpdate) > c.cacheTTL {
		return nil
	}

	return c.callbackMetrics
}

// setCallbackMetrics 设置回调指标缓存
func (c *MetricsCache) setCallbackMetrics(metrics *CallbackMetrics) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.callbackMetrics = metrics
	c.lastUpdate = time.Now()
}

// getSystemMetrics 获取缓存的系统指标
func (c *MetricsCache) getSystemMetrics() *SystemMetrics {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.systemMetrics == nil || time.Since(c.lastUpdate) > c.cacheTTL {
		return nil
	}

	return c.systemMetrics
}

// setSystemMetrics 设置系统指标缓存
func (c *MetricsCache) setSystemMetrics(metrics *SystemMetrics) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.systemMetrics = metrics
	c.lastUpdate = time.Now()
}

// CalculateAllMetrics 计算所有指标
func (c *MetricsCalculator) CalculateAllMetrics(ctx context.Context) (*AllMetrics, error) {
	businessMetrics, err := c.CalculateBusinessMetrics(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate business metrics: %w", err)
	}

	callbackMetrics, err := c.CalculateCallbackMetrics(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate callback metrics: %w", err)
	}

	systemMetrics, err := c.CalculateSystemMetrics(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate system metrics: %w", err)
	}

	return &AllMetrics{
		Business: businessMetrics,
		Callback: callbackMetrics,
		System:   systemMetrics,
	}, nil
}

// AllMetrics 所有指标
type AllMetrics struct {
	Business *BusinessMetrics `json:"business"`
	Callback *CallbackMetrics `json:"callback"`
	System   *SystemMetrics   `json:"system"`
}

// GetTrendData 获取趋势数据
func (c *MetricsCalculator) GetTrendData(ctx context.Context, duration time.Duration, interval time.Duration) (*TrendData, error) {
	now := time.Now()
	start := now.Add(-duration)

	var dataPoints []*TrendDataPoint

	for t := start; t.Before(now); t = t.Add(interval) {
		endTime := t.Add(interval)
		if endTime.After(now) {
			endTime = now
		}

		// 获取时间段内的任务统计
		taskStats, err := c.taskRepo.GetTaskStatsByTimeRange(ctx, t, endTime)
		if err != nil {
			logx.Errorf("Failed to get task stats for trend: %v", err)
			continue
		}

		// 获取回调统计
		callbackStats, err := c.logRepo.GetCallbackStatsByTimeRange(ctx, t, endTime)
		if err != nil {
			logx.Errorf("Failed to get callback stats for trend: %v", err)
			continue
		}

		dataPoint := &TrendDataPoint{
			Timestamp:        t,
			TotalTasks:       taskStats.Total,
			CompletedTasks:   taskStats.Completed,
			FailedTasks:      taskStats.Failed,
			TotalCallbacks:   callbackStats.Total,
			SuccessCallbacks: callbackStats.Success,
			AvgDuration:      callbackStats.AvgDuration,
		}

		dataPoints = append(dataPoints, dataPoint)
	}

	return &TrendData{
		Duration:   duration,
		Interval:   interval,
		DataPoints: dataPoints,
	}, nil
}

// TrendData 趋势数据
type TrendData struct {
	Duration   time.Duration     `json:"duration"`
	Interval   time.Duration     `json:"interval"`
	DataPoints []*TrendDataPoint `json:"data_points"`
}

// TrendDataPoint 趋势数据点
type TrendDataPoint struct {
	Timestamp        time.Time `json:"timestamp"`
	TotalTasks       int64     `json:"total_tasks"`
	CompletedTasks   int64     `json:"completed_tasks"`
	FailedTasks      int64     `json:"failed_tasks"`
	TotalCallbacks   int64     `json:"total_callbacks"`
	SuccessCallbacks int64     `json:"success_callbacks"`
	AvgDuration      float64   `json:"avg_duration"`
}

// GetTopFailureReasons 获取主要失败原因
func (c *MetricsCalculator) GetTopFailureReasons(ctx context.Context, limit int) ([]*FailureReason, error) {
	// 暂时返回空结果，实际实现需要扩展repository接口
	// TODO: 实现GetTopFailureReasons方法
	return []*FailureReason{}, nil
}

// FailureReason 失败原因
type FailureReason struct {
	Reason string  `json:"reason"`
	Count  int64   `json:"count"`
	Rate   float64 `json:"rate"`
}

// GetCallbackHostStats 获取回调主机统计
func (c *MetricsCalculator) GetCallbackHostStats(ctx context.Context) ([]*CallbackHostStat, error) {
	// 暂时返回空结果，实际实现需要扩展repository接口
	// TODO: 实现GetCallbackHostStats方法
	return []*CallbackHostStat{}, nil
}

// CallbackHostStat 回调主机统计
type CallbackHostStat struct {
	Host         string  `json:"host"`
	TotalCount   int64   `json:"total_count"`
	SuccessCount int64   `json:"success_count"`
	FailureCount int64   `json:"failure_count"`
	SuccessRate  float64 `json:"success_rate"`
	AvgDuration  float64 `json:"avg_duration"`
}

// InvalidateCache 清除缓存
func (c *MetricsCalculator) InvalidateCache() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.cache.mu.Lock()
	defer c.cache.mu.Unlock()

	c.cache.businessMetrics = nil
	c.cache.callbackMetrics = nil
	c.cache.systemMetrics = nil
	c.cache.lastUpdate = time.Time{}
}

// SetDBConnector 设置数据库连接器
func (c *MetricsCalculator) SetDBConnector(connector DBConnector) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.dbConnector = connector
}

// SetRedisChecker 设置Redis检查器
func (c *MetricsCalculator) SetRedisChecker(checker RedisChecker) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.redisChecker = checker
}
