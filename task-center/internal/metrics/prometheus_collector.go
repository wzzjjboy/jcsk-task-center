package metrics

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// PrometheusMetricsCollector Prometheus指标收集器
type PrometheusMetricsCollector struct {
	// 任务指标
	taskTotalCounter   *prometheus.CounterVec
	taskSuccessCounter *prometheus.CounterVec
	taskFailedCounter  *prometheus.CounterVec
	taskDurationHist   *prometheus.HistogramVec
	activeTasksGauge   prometheus.Gauge
	pendingTasksGauge  prometheus.Gauge

	// 回调指标
	callbackTotalCounter   *prometheus.CounterVec
	callbackSuccessCounter *prometheus.CounterVec
	callbackTimeoutCounter *prometheus.CounterVec
	callbackDurationHist   *prometheus.HistogramVec
	callbackRetriesHist    *prometheus.HistogramVec

	// 系统指标
	cpuUsageGauge        prometheus.Gauge
	memoryUsageGauge     prometheus.Gauge
	goroutineCountGauge  prometheus.Gauge
	dbConnectionsGauge   *prometheus.GaugeVec
	redisConnectionGauge prometheus.Gauge

	// 注册器
	registry *prometheus.Registry
	mu       sync.RWMutex
}

// NewPrometheusMetricsCollector 创建Prometheus指标收集器
func NewPrometheusMetricsCollector() *PrometheusMetricsCollector {
	collector := &PrometheusMetricsCollector{
		registry: prometheus.NewRegistry(),
	}

	collector.initTaskMetrics()
	collector.initCallbackMetrics()
	collector.initSystemMetrics()
	collector.registerMetrics()

	return collector
}

// initTaskMetrics 初始化任务指标
func (c *PrometheusMetricsCollector) initTaskMetrics() {
	// 任务总数计数器
	c.taskTotalCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "callback_task_total",
			Help: "Total number of callback tasks",
		},
		[]string{"task_type", "business_id", "callback_host"},
	)

	// 任务成功计数器
	c.taskSuccessCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "callback_task_success_total",
			Help: "Total number of successful callback tasks",
		},
		[]string{"task_type", "business_id", "callback_host"},
	)

	// 任务失败计数器
	c.taskFailedCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "callback_task_failed_total",
			Help: "Total number of failed callback tasks",
		},
		[]string{"task_type", "business_id", "callback_host", "error_type"},
	)

	// 任务执行时间直方图
	c.taskDurationHist = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "callback_task_duration_seconds",
			Help:    "Duration of callback task execution in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"task_type", "business_id", "callback_host", "status"},
	)

	// 活跃任务数量
	c.activeTasksGauge = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "callback_active_tasks",
			Help: "Number of currently active callback tasks",
		},
	)

	// 待处理任务数量
	c.pendingTasksGauge = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "callback_pending_tasks",
			Help: "Number of pending callback tasks",
		},
	)
}

// initCallbackMetrics 初始化回调指标
func (c *PrometheusMetricsCollector) initCallbackMetrics() {
	// 回调请求总数
	c.callbackTotalCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "callback_requests_total",
			Help: "Total number of callback requests",
		},
		[]string{"url_host", "method", "status_code"},
	)

	// 回调成功计数器
	c.callbackSuccessCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "callback_requests_success_total",
			Help: "Total number of successful callback requests",
		},
		[]string{"url_host", "method"},
	)

	// 回调超时计数器
	c.callbackTimeoutCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "callback_requests_timeout_total",
			Help: "Total number of timeout callback requests",
		},
		[]string{"url_host", "method"},
	)

	// 回调响应时间直方图
	c.callbackDurationHist = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "callback_request_duration_seconds",
			Help:    "Duration of callback requests in seconds",
			Buckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
		},
		[]string{"url_host", "method", "status_code"},
	)

	// 回调重试次数直方图
	c.callbackRetriesHist = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "callback_retries_total",
			Help:    "Number of callback retries",
			Buckets: []float64{0, 1, 2, 3, 4, 5, 10},
		},
		[]string{"url_host", "final_status"},
	)
}

// initSystemMetrics 初始化系统指标
func (c *PrometheusMetricsCollector) initSystemMetrics() {
	// CPU使用率
	c.cpuUsageGauge = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "system_cpu_usage_percent",
			Help: "Current CPU usage percentage",
		},
	)

	// 内存使用率
	c.memoryUsageGauge = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "system_memory_usage_bytes",
			Help: "Current memory usage in bytes",
		},
	)

	// Goroutine数量
	c.goroutineCountGauge = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "system_goroutines_count",
			Help: "Current number of goroutines",
		},
	)

	// 数据库连接数
	c.dbConnectionsGauge = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "database_connections",
			Help: "Number of database connections",
		},
		[]string{"state"}, // active, idle
	)

	// Redis连接状态
	c.redisConnectionGauge = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "redis_connection_status",
			Help: "Redis connection status (1=connected, 0=disconnected)",
		},
	)
}

// registerMetrics 注册所有指标
func (c *PrometheusMetricsCollector) registerMetrics() {
	// 注册任务指标
	c.registry.MustRegister(c.taskTotalCounter)
	c.registry.MustRegister(c.taskSuccessCounter)
	c.registry.MustRegister(c.taskFailedCounter)
	c.registry.MustRegister(c.taskDurationHist)
	c.registry.MustRegister(c.activeTasksGauge)
	c.registry.MustRegister(c.pendingTasksGauge)

	// 注册回调指标
	c.registry.MustRegister(c.callbackTotalCounter)
	c.registry.MustRegister(c.callbackSuccessCounter)
	c.registry.MustRegister(c.callbackTimeoutCounter)
	c.registry.MustRegister(c.callbackDurationHist)
	c.registry.MustRegister(c.callbackRetriesHist)

	// 注册系统指标
	c.registry.MustRegister(c.cpuUsageGauge)
	c.registry.MustRegister(c.memoryUsageGauge)
	c.registry.MustRegister(c.goroutineCountGauge)
	c.registry.MustRegister(c.dbConnectionsGauge)
	c.registry.MustRegister(c.redisConnectionGauge)
}

// GetRegistry 获取Prometheus注册器
func (c *PrometheusMetricsCollector) GetRegistry() *prometheus.Registry {
	return c.registry
}

// IncrementTaskTotal 增加任务总数
func (c *PrometheusMetricsCollector) IncrementTaskTotal(labels map[string]string) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	c.taskTotalCounter.With(prometheus.Labels{
		"task_type":     getLabel(labels, "task_type", "callback"),
		"business_id":   getLabel(labels, "business_id", ""),
		"callback_host": getLabel(labels, "callback_host", ""),
	}).Inc()
}

// IncrementTaskSuccess 增加任务成功数
func (c *PrometheusMetricsCollector) IncrementTaskSuccess(labels map[string]string) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	c.taskSuccessCounter.With(prometheus.Labels{
		"task_type":     getLabel(labels, "task_type", "callback"),
		"business_id":   getLabel(labels, "business_id", ""),
		"callback_host": getLabel(labels, "callback_host", ""),
	}).Inc()
}

// IncrementTaskFailed 增加任务失败数
func (c *PrometheusMetricsCollector) IncrementTaskFailed(labels map[string]string, errorType string) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	c.taskFailedCounter.With(prometheus.Labels{
		"task_type":     getLabel(labels, "task_type", "callback"),
		"business_id":   getLabel(labels, "business_id", ""),
		"callback_host": getLabel(labels, "callback_host", ""),
		"error_type":    errorType,
	}).Inc()
}

// RecordTaskDuration 记录任务执行时间
func (c *PrometheusMetricsCollector) RecordTaskDuration(duration time.Duration, labels map[string]string) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	c.taskDurationHist.With(prometheus.Labels{
		"task_type":     getLabel(labels, "task_type", "callback"),
		"business_id":   getLabel(labels, "business_id", ""),
		"callback_host": getLabel(labels, "callback_host", ""),
		"status":        getLabel(labels, "status", ""),
	}).Observe(duration.Seconds())
}

// SetActiveTasksGauge 设置活跃任务数
func (c *PrometheusMetricsCollector) SetActiveTasksGauge(count int64) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	c.activeTasksGauge.Set(float64(count))
}

// SetPendingTasksGauge 设置待处理任务数
func (c *PrometheusMetricsCollector) SetPendingTasksGauge(count int64) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	c.pendingTasksGauge.Set(float64(count))
}

// UpdateSystemMetrics 更新系统指标
func (c *PrometheusMetricsCollector) UpdateSystemMetrics(ctx context.Context) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// 更新Goroutine数量
	c.goroutineCountGauge.Set(float64(runtime.NumGoroutine()))

	// 更新内存使用情况
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	c.memoryUsageGauge.Set(float64(m.Alloc))
}

// IncrementCallbackTotal 增加回调请求总数
func (c *PrometheusMetricsCollector) IncrementCallbackTotal(url string, method string) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	host := extractHost(url)
	c.callbackTotalCounter.With(prometheus.Labels{
		"url_host":    host,
		"method":      method,
		"status_code": "",
	}).Inc()
}

// IncrementCallbackSuccess 增加回调成功数
func (c *PrometheusMetricsCollector) IncrementCallbackSuccess(url string, statusCode int) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	host := extractHost(url)
	c.callbackSuccessCounter.With(prometheus.Labels{
		"url_host": host,
		"method":   "POST",
	}).Inc()

	c.callbackTotalCounter.With(prometheus.Labels{
		"url_host":    host,
		"method":      "POST",
		"status_code": formatStatusCode(statusCode),
	}).Inc()
}

// IncrementCallbackTimeout 增加回调超时数
func (c *PrometheusMetricsCollector) IncrementCallbackTimeout(url string) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	host := extractHost(url)
	c.callbackTimeoutCounter.With(prometheus.Labels{
		"url_host": host,
		"method":   "POST",
	}).Inc()
}

// RecordCallbackDuration 记录回调响应时间
func (c *PrometheusMetricsCollector) RecordCallbackDuration(duration time.Duration, url string, statusCode int) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	host := extractHost(url)
	c.callbackDurationHist.With(prometheus.Labels{
		"url_host":    host,
		"method":      "POST",
		"status_code": formatStatusCode(statusCode),
	}).Observe(duration.Seconds())
}

// RecordCallbackRetries 记录回调重试次数
func (c *PrometheusMetricsCollector) RecordCallbackRetries(retryCount int, url string, finalStatus string) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	host := extractHost(url)
	c.callbackRetriesHist.With(prometheus.Labels{
		"url_host":     host,
		"final_status": finalStatus,
	}).Observe(float64(retryCount))
}

// RecordCPUUsage 记录CPU使用率
func (c *PrometheusMetricsCollector) RecordCPUUsage(usage float64) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	c.cpuUsageGauge.Set(usage)
}

// RecordMemoryUsage 记录内存使用量
func (c *PrometheusMetricsCollector) RecordMemoryUsage(usage float64) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	c.memoryUsageGauge.Set(usage)
}

// RecordGoroutineCount 记录Goroutine数量
func (c *PrometheusMetricsCollector) RecordGoroutineCount(count int64) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	c.goroutineCountGauge.Set(float64(count))
}

// RecordDBConnections 记录数据库连接数
func (c *PrometheusMetricsCollector) RecordDBConnections(active, idle int64) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	c.dbConnectionsGauge.With(prometheus.Labels{"state": "active"}).Set(float64(active))
	c.dbConnectionsGauge.With(prometheus.Labels{"state": "idle"}).Set(float64(idle))
}

// SetRedisConnectionStatus 设置Redis连接状态
func (c *PrometheusMetricsCollector) SetRedisConnectionStatus(connected bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if connected {
		c.redisConnectionGauge.Set(1)
	} else {
		c.redisConnectionGauge.Set(0)
	}
}

// extractHost 从URL中提取主机名
func extractHost(url string) string {
	if url == "" {
		return "unknown"
	}

	// 简单的主机名提取逻辑
	if len(url) > 8 && (url[:7] == "http://" || url[:8] == "https://") {
		start := 7
		if url[:8] == "https://" {
			start = 8
		}

		end := start
		for i := start; i < len(url); i++ {
			if url[i] == '/' || url[i] == ':' {
				break
			}
			end = i + 1
		}

		if end > start {
			return url[start:end]
		}
	}

	return "unknown"
}

// formatStatusCode 格式化状态码为字符串
func formatStatusCode(statusCode int) string {
	if statusCode == 0 {
		return "0"
	}
	return fmt.Sprintf("%d", statusCode)
}

// getLabel 获取标签值，如果不存在则返回默认值
func getLabel(labels map[string]string, key, defaultValue string) string {
	if value, exists := labels[key]; exists {
		return value
	}
	return defaultValue
}
