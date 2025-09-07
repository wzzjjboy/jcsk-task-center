package monitor

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// MetricsCollector 指标收集器接口
type MetricsCollector interface {
	// 记录消息生产指标
	RecordProducedMessage(topicName string, success bool)

	// 记录消息消费指标
	RecordConsumedMessage(topicName string, success bool, duration time.Duration)

	// 记录消息失败指标
	RecordFailedMessage(topicName string, errorType string)

	// 记录队列状态指标
	RecordQueueStatus(topicName string, messageCount int64, consumerCount int)

	// 获取指标数据
	GetMetrics() map[string]interface{}

	// 导出Prometheus格式指标
	ExportPrometheusMetrics() string
}

// HealthChecker 健康检查器接口
type HealthChecker interface {
	// 检查系统健康状态
	CheckHealth(ctx context.Context) *HealthStatus

	// 检查数据库连接
	CheckDatabase(ctx context.Context) bool

	// 检查队列连接
	CheckQueue(ctx context.Context, queueType string) bool

	// 检查外部服务
	CheckExternalServices(ctx context.Context) map[string]bool
}

// HealthStatus 健康状态
type HealthStatus struct {
	Status    string                 `json:"status"` // healthy, unhealthy, degraded
	Timestamp time.Time              `json:"timestamp"`
	Services  map[string]string      `json:"services"` // 各个服务的状态
	Details   map[string]interface{} `json:"details,omitempty"`
}

// MetricData 指标数据
type MetricData struct {
	Name      string            `json:"name"`
	Type      string            `json:"type"` // counter, gauge, histogram
	Value     float64           `json:"value"`
	Labels    map[string]string `json:"labels"`
	Timestamp time.Time         `json:"timestamp"`
	Help      string            `json:"help"`
}

// DefaultMetricsCollector 默认指标收集器实现
type DefaultMetricsCollector struct {
	metrics map[string]*MetricData
	mu      sync.RWMutex
}

// NewMetricsCollector 创建指标收集器
func NewMetricsCollector() MetricsCollector {
	return &DefaultMetricsCollector{
		metrics: make(map[string]*MetricData),
	}
}

// RecordProducedMessage 记录消息生产指标
func (c *DefaultMetricsCollector) RecordProducedMessage(topicName string, success bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// 总生产消息数
	key := "message_center_produced_total"
	if metric, exists := c.metrics[key]; exists {
		metric.Value++
		metric.Timestamp = time.Now()
	} else {
		c.metrics[key] = &MetricData{
			Name:      key,
			Type:      "counter",
			Value:     1,
			Labels:    map[string]string{"topic": topicName},
			Timestamp: time.Now(),
			Help:      "Total number of produced messages",
		}
	}

	// 成功/失败计数
	status := "success"
	if !success {
		status = "failed"
	}
	statusKey := "message_center_produced_status_total"
	if metric, exists := c.metrics[statusKey]; exists {
		metric.Value++
		metric.Timestamp = time.Now()
	} else {
		c.metrics[statusKey] = &MetricData{
			Name:      statusKey,
			Type:      "counter",
			Value:     1,
			Labels:    map[string]string{"topic": topicName, "status": status},
			Timestamp: time.Now(),
			Help:      "Total number of produced messages by status",
		}
	}
}

// RecordConsumedMessage 记录消息消费指标
func (c *DefaultMetricsCollector) RecordConsumedMessage(topicName string, success bool, duration time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// 总消费消息数
	key := "message_center_consumed_total"
	if metric, exists := c.metrics[key]; exists {
		metric.Value++
		metric.Timestamp = time.Now()
	} else {
		c.metrics[key] = &MetricData{
			Name:      key,
			Type:      "counter",
			Value:     1,
			Labels:    map[string]string{"topic": topicName},
			Timestamp: time.Now(),
			Help:      "Total number of consumed messages",
		}
	}

	// 处理时间
	durationKey := "message_center_consume_duration_ms"
	if metric, exists := c.metrics[durationKey]; exists {
		// 简单平均值计算，实际应该使用histogram
		metric.Value = (metric.Value + float64(duration.Milliseconds())) / 2
		metric.Timestamp = time.Now()
	} else {
		c.metrics[durationKey] = &MetricData{
			Name:      durationKey,
			Type:      "gauge",
			Value:     float64(duration.Milliseconds()),
			Labels:    map[string]string{"topic": topicName},
			Timestamp: time.Now(),
			Help:      "Average message consume duration in milliseconds",
		}
	}
}

// RecordFailedMessage 记录消息失败指标
func (c *DefaultMetricsCollector) RecordFailedMessage(topicName string, errorType string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := "message_center_failed_total"
	if metric, exists := c.metrics[key]; exists {
		metric.Value++
		metric.Timestamp = time.Now()
	} else {
		c.metrics[key] = &MetricData{
			Name:      key,
			Type:      "counter",
			Value:     1,
			Labels:    map[string]string{"topic": topicName, "error_type": errorType},
			Timestamp: time.Now(),
			Help:      "Total number of failed messages",
		}
	}
}

// RecordQueueStatus 记录队列状态指标
func (c *DefaultMetricsCollector) RecordQueueStatus(topicName string, messageCount int64, consumerCount int) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// 队列深度
	depthKey := "message_center_queue_depth"
	c.metrics[depthKey] = &MetricData{
		Name:      depthKey,
		Type:      "gauge",
		Value:     float64(messageCount),
		Labels:    map[string]string{"topic": topicName},
		Timestamp: time.Now(),
		Help:      "Current queue depth",
	}

	// 消费者数量
	consumerKey := "message_center_consumers_count"
	c.metrics[consumerKey] = &MetricData{
		Name:      consumerKey,
		Type:      "gauge",
		Value:     float64(consumerCount),
		Labels:    map[string]string{"topic": topicName},
		Timestamp: time.Now(),
		Help:      "Current number of consumers",
	}
}

// GetMetrics 获取指标数据
func (c *DefaultMetricsCollector) GetMetrics() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()

	result := make(map[string]interface{})
	for key, metric := range c.metrics {
		result[key] = metric
	}
	return result
}

// ExportPrometheusMetrics 导出Prometheus格式指标
func (c *DefaultMetricsCollector) ExportPrometheusMetrics() string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	var result string
	for _, metric := range c.metrics {
		// 简化的Prometheus格式输出
		result += "# HELP " + metric.Name + " " + metric.Help + "\n"
		result += "# TYPE " + metric.Name + " " + metric.Type + "\n"

		labels := ""
		if len(metric.Labels) > 0 {
			labels = "{"
			first := true
			for k, v := range metric.Labels {
				if !first {
					labels += ","
				}
				labels += k + `="` + v + `"`
				first = false
			}
			labels += "}"
		}

		result += metric.Name + labels + " " + fmt.Sprintf("%.2f", metric.Value) + "\n\n"
	}
	return result
}

// DefaultHealthChecker 默认健康检查器实现
type DefaultHealthChecker struct {
	// TODO: 添加依赖的服务连接
}

// NewHealthChecker 创建健康检查器
func NewHealthChecker() HealthChecker {
	return &DefaultHealthChecker{}
}

// CheckHealth 检查系统健康状态
func (h *DefaultHealthChecker) CheckHealth(ctx context.Context) *HealthStatus {
	status := &HealthStatus{
		Status:    "healthy",
		Timestamp: time.Now(),
		Services:  make(map[string]string),
		Details:   make(map[string]interface{}),
	}

	// 检查数据库
	if h.CheckDatabase(ctx) {
		status.Services["database"] = "healthy"
	} else {
		status.Services["database"] = "unhealthy"
		status.Status = "degraded"
	}

	// 检查队列
	if h.CheckQueue(ctx, "rabbitmq") {
		status.Services["queue"] = "healthy"
	} else {
		status.Services["queue"] = "unhealthy"
		status.Status = "degraded"
	}

	// 检查外部服务
	externalServices := h.CheckExternalServices(ctx)
	for service, healthy := range externalServices {
		if healthy {
			status.Services[service] = "healthy"
		} else {
			status.Services[service] = "unhealthy"
			status.Status = "degraded"
		}
	}

	return status
}

// CheckDatabase 检查数据库连接
func (h *DefaultHealthChecker) CheckDatabase(ctx context.Context) bool {
	// TODO: 实现数据库连接检查
	return true
}

// CheckQueue 检查队列连接
func (h *DefaultHealthChecker) CheckQueue(ctx context.Context, queueType string) bool {
	// TODO: 实现队列连接检查
	return true
}

// CheckExternalServices 检查外部服务
func (h *DefaultHealthChecker) CheckExternalServices(ctx context.Context) map[string]bool {
	// TODO: 实现外部服务检查
	return map[string]bool{
		"delay_task_service": true,
	}
}
