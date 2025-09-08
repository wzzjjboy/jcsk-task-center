package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"message-center/internal/monitor"

	"github.com/zeromicro/go-zero/core/logx"
)

// MonitorService 监控服务接口
type MonitorService interface {
	// 记录消息生产指标
	RecordMessageProduced(topicName string, success bool, duration time.Duration)

	// 记录消息消费指标
	RecordMessageConsumed(topicName string, consumerName string, success bool, duration time.Duration)

	// 记录队列连接指标
	RecordQueueConnection(driverType string, success bool, duration time.Duration)

	// 记录错误指标
	RecordError(errorType string, topicName string, details string)

	// 获取指标快照
	GetMetricsSnapshot() *monitor.MetricsSnapshot

	// 获取Prometheus格式的指标
	GetPrometheusMetrics() string

	// 获取完整的Prometheus指标（包含业务指标）
	GetFullPrometheusMetrics(ctx context.Context) string

	// 获取Topic统计信息
	GetTopicStatistics(ctx context.Context, topicName string) (*TopicStatistics, error)

	// 获取系统健康状态
	GetHealthStatus() *HealthStatus

	// 重置指标
	ResetMetrics()
}

// TopicStatistics Topic统计信息
type TopicStatistics struct {
	TopicName       string        `json:"topic_name"`
	ProducedTotal   int64         `json:"produced_total"`
	ConsumedTotal   int64         `json:"consumed_total"`
	SuccessRate     float64       `json:"success_rate"`
	FailureRate     float64       `json:"failure_rate"`
	AvgProduceTime  time.Duration `json:"avg_produce_time"`
	AvgConsumeTime  time.Duration `json:"avg_consume_time"`
	LastActivity    time.Time     `json:"last_activity"`
	ActiveConsumers int           `json:"active_consumers"`
}

// HealthStatus 系统健康状态
type HealthStatus struct {
	Status        string            `json:"status"` // healthy, degraded, unhealthy
	Uptime        time.Duration     `json:"uptime"`
	TotalMessages int64             `json:"total_messages"`
	SuccessRate   float64           `json:"success_rate"`
	ErrorRate     float64           `json:"error_rate"`
	QueueStatus   map[string]string `json:"queue_status"` // driver -> status
	LastError     string            `json:"last_error,omitempty"`
	LastErrorTime *time.Time        `json:"last_error_time,omitempty"`
	Timestamp     time.Time         `json:"timestamp"`
}

// DefaultMonitorService 默认监控服务实现
type DefaultMonitorService struct {
	metricsCollector         monitor.MetricsCollector
	businessMetricsCollector monitor.BusinessMetricsCollector
	startTime                time.Time
	lastError                string
	lastErrorTime            *time.Time
}

// NewMonitorService 创建监控服务
func NewMonitorService(metricsCollector monitor.MetricsCollector) MonitorService {
	return &DefaultMonitorService{
		metricsCollector: metricsCollector,
		startTime:        time.Now(),
	}
}

// NewMonitorServiceWithBusiness 创建带业务指标的监控服务
func NewMonitorServiceWithBusiness(
	metricsCollector monitor.MetricsCollector,
	businessMetricsCollector monitor.BusinessMetricsCollector,
) MonitorService {
	return &DefaultMonitorService{
		metricsCollector:         metricsCollector,
		businessMetricsCollector: businessMetricsCollector,
		startTime:                time.Now(),
	}
}

// RecordMessageProduced 记录消息生产指标
func (s *DefaultMonitorService) RecordMessageProduced(topicName string, success bool, duration time.Duration) {
	s.metricsCollector.RecordMessageProduced(topicName, success, duration)
}

// RecordMessageConsumed 记录消息消费指标
func (s *DefaultMonitorService) RecordMessageConsumed(topicName string, consumerName string, success bool, duration time.Duration) {
	s.metricsCollector.RecordMessageConsumed(topicName, consumerName, success, duration)
}

// RecordQueueConnection 记录队列连接指标
func (s *DefaultMonitorService) RecordQueueConnection(driverType string, success bool, duration time.Duration) {
	s.metricsCollector.RecordQueueConnection(driverType, success, duration)
}

// RecordError 记录错误指标
func (s *DefaultMonitorService) RecordError(errorType string, topicName string, details string) {
	s.metricsCollector.RecordError(errorType, topicName, details)

	// 更新最后错误信息
	s.lastError = fmt.Sprintf("%s: %s", errorType, details)
	now := time.Now()
	s.lastErrorTime = &now
}

// GetMetricsSnapshot 获取指标快照
func (s *DefaultMonitorService) GetMetricsSnapshot() *monitor.MetricsSnapshot {
	return s.metricsCollector.GetMetricsSnapshot()
}

// GetPrometheusMetrics 获取Prometheus格式的指标
func (s *DefaultMonitorService) GetPrometheusMetrics() string {
	snapshot := s.metricsCollector.GetMetricsSnapshot()

	var metrics strings.Builder

	// 消息生产指标
	metrics.WriteString("# HELP messages_produced_total Total number of messages produced\n")
	metrics.WriteString("# TYPE messages_produced_total counter\n")
	metrics.WriteString(fmt.Sprintf("messages_produced_total %d\n", snapshot.ProducedTotal))

	metrics.WriteString("# HELP messages_produced_success Total number of successfully produced messages\n")
	metrics.WriteString("# TYPE messages_produced_success counter\n")
	metrics.WriteString(fmt.Sprintf("messages_produced_success %d\n", snapshot.ProducedSuccess))

	metrics.WriteString("# HELP messages_produced_failed Total number of failed message productions\n")
	metrics.WriteString("# TYPE messages_produced_failed counter\n")
	metrics.WriteString(fmt.Sprintf("messages_produced_failed %d\n", snapshot.ProducedFailed))

	// 按Topic的生产指标
	metrics.WriteString("# HELP messages_produced_by_topic Total number of messages produced by topic\n")
	metrics.WriteString("# TYPE messages_produced_by_topic counter\n")
	for topic, count := range snapshot.ProducedByTopic {
		metrics.WriteString(fmt.Sprintf("messages_produced_by_topic{topic=\"%s\"} %d\n", topic, count))
	}

	// 消息消费指标
	metrics.WriteString("# HELP messages_consumed_total Total number of messages consumed\n")
	metrics.WriteString("# TYPE messages_consumed_total counter\n")
	metrics.WriteString(fmt.Sprintf("messages_consumed_total %d\n", snapshot.ConsumedTotal))

	metrics.WriteString("# HELP messages_consumed_success Total number of successfully consumed messages\n")
	metrics.WriteString("# TYPE messages_consumed_success counter\n")
	metrics.WriteString(fmt.Sprintf("messages_consumed_success %d\n", snapshot.ConsumedSuccess))

	metrics.WriteString("# HELP messages_consumed_failed Total number of failed message consumptions\n")
	metrics.WriteString("# TYPE messages_consumed_failed counter\n")
	metrics.WriteString(fmt.Sprintf("messages_consumed_failed %d\n", snapshot.ConsumedFailed))

	// 按Topic的消费指标
	metrics.WriteString("# HELP messages_consumed_by_topic Total number of messages consumed by topic\n")
	metrics.WriteString("# TYPE messages_consumed_by_topic counter\n")
	for topic, count := range snapshot.ConsumedByTopic {
		metrics.WriteString(fmt.Sprintf("messages_consumed_by_topic{topic=\"%s\"} %d\n", topic, count))
	}

	// 队列连接指标
	metrics.WriteString("# HELP queue_connections_total Total number of queue connections\n")
	metrics.WriteString("# TYPE queue_connections_total counter\n")
	metrics.WriteString(fmt.Sprintf("queue_connections_total %d\n", snapshot.ConnectionTotal))

	metrics.WriteString("# HELP queue_connections_success Total number of successful queue connections\n")
	metrics.WriteString("# TYPE queue_connections_success counter\n")
	metrics.WriteString(fmt.Sprintf("queue_connections_success %d\n", snapshot.ConnectionSuccess))

	metrics.WriteString("# HELP queue_connections_failed Total number of failed queue connections\n")
	metrics.WriteString("# TYPE queue_connections_failed counter\n")
	metrics.WriteString(fmt.Sprintf("queue_connections_failed %d\n", snapshot.ConnectionFailed))

	// 按驱动类型的连接指标
	metrics.WriteString("# HELP queue_connections_by_type Total number of queue connections by driver type\n")
	metrics.WriteString("# TYPE queue_connections_by_type counter\n")
	for driverType, count := range snapshot.ConnectionByType {
		metrics.WriteString(fmt.Sprintf("queue_connections_by_type{driver=\"%s\"} %d\n", driverType, count))
	}

	// 错误指标
	metrics.WriteString("# HELP errors_total Total number of errors\n")
	metrics.WriteString("# TYPE errors_total counter\n")
	metrics.WriteString(fmt.Sprintf("errors_total %d\n", snapshot.ErrorTotal))

	// 按错误类型的指标
	metrics.WriteString("# HELP errors_by_type Total number of errors by type\n")
	metrics.WriteString("# TYPE errors_by_type counter\n")
	for errorType, count := range snapshot.ErrorByType {
		metrics.WriteString(fmt.Sprintf("errors_by_type{type=\"%s\"} %d\n", errorType, count))
	}

	// 按Topic的错误指标
	metrics.WriteString("# HELP errors_by_topic Total number of errors by topic\n")
	metrics.WriteString("# TYPE errors_by_topic counter\n")
	for topic, count := range snapshot.ErrorByTopic {
		metrics.WriteString(fmt.Sprintf("errors_by_topic{topic=\"%s\"} %d\n", topic, count))
	}

	// 性能指标
	metrics.WriteString("# HELP message_produce_duration_seconds Average message production duration in seconds\n")
	metrics.WriteString("# TYPE message_produce_duration_seconds gauge\n")
	metrics.WriteString(fmt.Sprintf("message_produce_duration_seconds %f\n", snapshot.AvgProduceLatency.Seconds()))

	metrics.WriteString("# HELP message_consume_duration_seconds Average message consumption duration in seconds\n")
	metrics.WriteString("# TYPE message_consume_duration_seconds gauge\n")
	metrics.WriteString(fmt.Sprintf("message_consume_duration_seconds %f\n", snapshot.AvgConsumeLatency.Seconds()))

	// 系统运行时间
	uptime := time.Since(s.startTime)
	metrics.WriteString("# HELP system_uptime_seconds System uptime in seconds\n")
	metrics.WriteString("# TYPE system_uptime_seconds gauge\n")
	metrics.WriteString(fmt.Sprintf("system_uptime_seconds %f\n", uptime.Seconds()))

	// 系统时间戳
	metrics.WriteString("# HELP system_timestamp Current system timestamp\n")
	metrics.WriteString("# TYPE system_timestamp gauge\n")
	metrics.WriteString(fmt.Sprintf("system_timestamp %d\n", time.Now().Unix()))

	// 成功率指标
	if snapshot.ProducedTotal > 0 {
		produceSuccessRate := float64(snapshot.ProducedSuccess) / float64(snapshot.ProducedTotal)
		metrics.WriteString("# HELP message_produce_success_rate Message production success rate\n")
		metrics.WriteString("# TYPE message_produce_success_rate gauge\n")
		metrics.WriteString(fmt.Sprintf("message_produce_success_rate %f\n", produceSuccessRate))
	}

	if snapshot.ConsumedTotal > 0 {
		consumeSuccessRate := float64(snapshot.ConsumedSuccess) / float64(snapshot.ConsumedTotal)
		metrics.WriteString("# HELP message_consume_success_rate Message consumption success rate\n")
		metrics.WriteString("# TYPE message_consume_success_rate gauge\n")
		metrics.WriteString(fmt.Sprintf("message_consume_success_rate %f\n", consumeSuccessRate))
	}

	// 队列连接成功率
	if snapshot.ConnectionTotal > 0 {
		connectionSuccessRate := float64(snapshot.ConnectionSuccess) / float64(snapshot.ConnectionTotal)
		metrics.WriteString("# HELP queue_connection_success_rate Queue connection success rate\n")
		metrics.WriteString("# TYPE queue_connection_success_rate gauge\n")
		metrics.WriteString(fmt.Sprintf("queue_connection_success_rate %f\n", connectionSuccessRate))
	}

	return metrics.String()
}

// GetFullPrometheusMetrics 获取完整的Prometheus指标（包含业务指标）
func (s *DefaultMonitorService) GetFullPrometheusMetrics(ctx context.Context) string {
	// 获取基础指标
	baseMetrics := s.GetPrometheusMetrics()

	// 如果没有业务指标收集器，只返回基础指标
	if s.businessMetricsCollector == nil {
		return baseMetrics
	}

	// 获取业务指标
	businessSnapshot, err := s.businessMetricsCollector.GetBusinessMetricsSnapshot(ctx)
	if err != nil {
		logx.Errorf("get business metrics snapshot failed: %v", err)
		return baseMetrics
	}

	// 格式化业务指标
	businessMetrics := monitor.FormatBusinessMetricsForPrometheus(businessSnapshot)

	// 合并指标
	var fullMetrics strings.Builder
	fullMetrics.WriteString(baseMetrics)
	fullMetrics.WriteString("\n")
	fullMetrics.WriteString(businessMetrics)

	return fullMetrics.String()
}

// GetTopicStatistics 获取Topic统计信息
func (s *DefaultMonitorService) GetTopicStatistics(ctx context.Context, topicName string) (*TopicStatistics, error) {
	snapshot := s.metricsCollector.GetMetricsSnapshot()

	producedTotal := snapshot.ProducedByTopic[topicName]
	consumedTotal := snapshot.ConsumedByTopic[topicName]

	// 计算成功率和失败率（简化实现）
	var successRate, failureRate float64
	if snapshot.ProducedTotal > 0 {
		successRate = float64(snapshot.ProducedSuccess) / float64(snapshot.ProducedTotal)
		failureRate = float64(snapshot.ProducedFailed) / float64(snapshot.ProducedTotal)
	}

	stats := &TopicStatistics{
		TopicName:       topicName,
		ProducedTotal:   producedTotal,
		ConsumedTotal:   consumedTotal,
		SuccessRate:     successRate,
		FailureRate:     failureRate,
		AvgProduceTime:  snapshot.AvgProduceLatency,
		AvgConsumeTime:  snapshot.AvgConsumeLatency,
		LastActivity:    snapshot.Timestamp,
		ActiveConsumers: 0, // 需要从其他服务获取
	}

	return stats, nil
}

// GetHealthStatus 获取系统健康状态
func (s *DefaultMonitorService) GetHealthStatus() *HealthStatus {
	snapshot := s.metricsCollector.GetMetricsSnapshot()

	// 计算总体成功率和错误率
	var successRate, errorRate float64
	totalMessages := snapshot.ProducedTotal + snapshot.ConsumedTotal
	if totalMessages > 0 {
		successMessages := snapshot.ProducedSuccess + snapshot.ConsumedSuccess
		failedMessages := snapshot.ProducedFailed + snapshot.ConsumedFailed
		successRate = float64(successMessages) / float64(totalMessages)
		errorRate = float64(failedMessages) / float64(totalMessages)
	}

	// 确定系统状态
	status := "healthy"
	if errorRate > 0.1 { // 错误率超过10%
		status = "unhealthy"
	} else if errorRate > 0.05 { // 错误率超过5%
		status = "degraded"
	}

	health := &HealthStatus{
		Status:        status,
		Uptime:        time.Since(s.startTime),
		TotalMessages: totalMessages,
		SuccessRate:   successRate,
		ErrorRate:     errorRate,
		QueueStatus:   make(map[string]string),
		Timestamp:     time.Now(),
	}

	if s.lastErrorTime != nil {
		health.LastError = s.lastError
		health.LastErrorTime = s.lastErrorTime
	}

	// 设置队列状态（简化实现）
	for driverType := range snapshot.ConnectionByType {
		health.QueueStatus[driverType] = "connected"
	}

	return health
}

// ResetMetrics 重置指标
func (s *DefaultMonitorService) ResetMetrics() {
	s.metricsCollector.ResetMetrics()
	s.lastError = ""
	s.lastErrorTime = nil
	logx.Info("monitor service metrics reset")
}
