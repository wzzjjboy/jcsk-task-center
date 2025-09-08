package service

import (
	"context"
	"testing"
	"time"

	"message-center/internal/monitor"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockMetricsCollector MetricsCollector的Mock
type MockMetricsCollector struct {
	mock.Mock
}

func (m *MockMetricsCollector) RecordMessageProduced(topicName string, success bool, duration time.Duration) {
	m.Called(topicName, success, duration)
}

func (m *MockMetricsCollector) RecordMessageConsumed(topicName string, consumerName string, success bool, duration time.Duration) {
	m.Called(topicName, consumerName, success, duration)
}

func (m *MockMetricsCollector) RecordQueueConnection(driverType string, success bool, duration time.Duration) {
	m.Called(driverType, success, duration)
}

func (m *MockMetricsCollector) RecordError(errorType string, topicName string, details string) {
	m.Called(errorType, topicName, details)
}

func (m *MockMetricsCollector) GetMetricsSnapshot() *monitor.MetricsSnapshot {
	args := m.Called()
	return args.Get(0).(*monitor.MetricsSnapshot)
}

func (m *MockMetricsCollector) ResetMetrics() {
	m.Called()
}

// TestMonitorService_RecordMessageProduced 测试记录消息生产指标
func TestMonitorService_RecordMessageProduced(t *testing.T) {
	// 准备Mock
	mockCollector := &MockMetricsCollector{}

	// 创建服务
	service := NewMonitorService(mockCollector)

	topicName := "test-topic"
	success := true
	duration := 100 * time.Millisecond

	// 设置Mock期望
	mockCollector.On("RecordMessageProduced", topicName, success, duration).Return()

	// 执行测试
	service.RecordMessageProduced(topicName, success, duration)

	// 验证Mock调用
	mockCollector.AssertExpectations(t)
}

// TestMonitorService_RecordMessageConsumed 测试记录消息消费指标
func TestMonitorService_RecordMessageConsumed(t *testing.T) {
	// 准备Mock
	mockCollector := &MockMetricsCollector{}

	// 创建服务
	service := NewMonitorService(mockCollector)

	topicName := "test-topic"
	consumerName := "test-consumer"
	success := true
	duration := 200 * time.Millisecond

	// 设置Mock期望
	mockCollector.On("RecordMessageConsumed", topicName, consumerName, success, duration).Return()

	// 执行测试
	service.RecordMessageConsumed(topicName, consumerName, success, duration)

	// 验证Mock调用
	mockCollector.AssertExpectations(t)
}

// TestMonitorService_GetPrometheusMetrics 测试获取Prometheus格式指标
func TestMonitorService_GetPrometheusMetrics(t *testing.T) {
	// 准备Mock
	mockCollector := &MockMetricsCollector{}

	// 创建服务
	service := NewMonitorService(mockCollector)

	// 创建测试快照
	snapshot := &monitor.MetricsSnapshot{
		ProducedTotal:     100,
		ProducedSuccess:   95,
		ProducedFailed:    5,
		ProducedByTopic:   map[string]int64{"test-topic": 50, "another-topic": 50},
		ConsumedTotal:     90,
		ConsumedSuccess:   85,
		ConsumedFailed:    5,
		ConsumedByTopic:   map[string]int64{"test-topic": 45, "another-topic": 45},
		ConnectionTotal:   10,
		ConnectionSuccess: 9,
		ConnectionFailed:  1,
		ConnectionByType:  map[string]int64{"redis": 5, "rabbitmq": 5},
		ErrorTotal:        15,
		ErrorByType:       map[string]int64{"connection_error": 10, "timeout_error": 5},
		ErrorByTopic:      map[string]int64{"test-topic": 8, "another-topic": 7},
		AvgProduceLatency: 100 * time.Millisecond,
		AvgConsumeLatency: 200 * time.Millisecond,
		Timestamp:         time.Now(),
	}

	// 设置Mock期望
	mockCollector.On("GetMetricsSnapshot").Return(snapshot)

	// 执行测试
	metrics := service.GetPrometheusMetrics()

	// 验证结果
	assert.NotEmpty(t, metrics)
	assert.Contains(t, metrics, "messages_produced_total 100")
	assert.Contains(t, metrics, "messages_produced_success 95")
	assert.Contains(t, metrics, "messages_produced_failed 5")
	assert.Contains(t, metrics, "messages_consumed_total 90")
	assert.Contains(t, metrics, "messages_consumed_success 85")
	assert.Contains(t, metrics, "messages_consumed_failed 5")
	assert.Contains(t, metrics, "queue_connections_total 10")
	assert.Contains(t, metrics, "errors_total 15")
	assert.Contains(t, metrics, "message_produce_duration_seconds 0.100000")
	assert.Contains(t, metrics, "message_consume_duration_seconds 0.200000")

	// 验证按Topic的指标
	assert.Contains(t, metrics, "messages_produced_by_topic{topic=\"test-topic\"} 50")
	assert.Contains(t, metrics, "messages_consumed_by_topic{topic=\"test-topic\"} 45")

	// 验证按驱动类型的指标
	assert.Contains(t, metrics, "queue_connections_by_type{driver=\"redis\"} 5")
	assert.Contains(t, metrics, "queue_connections_by_type{driver=\"rabbitmq\"} 5")

	// 验证按错误类型的指标
	assert.Contains(t, metrics, "errors_by_type{type=\"connection_error\"} 10")
	assert.Contains(t, metrics, "errors_by_type{type=\"timeout_error\"} 5")

	// 验证系统运行时间指标存在
	assert.Contains(t, metrics, "system_uptime_seconds")

	// 验证Mock调用
	mockCollector.AssertExpectations(t)
}

// TestMonitorService_GetTopicStatistics 测试获取Topic统计信息
func TestMonitorService_GetTopicStatistics(t *testing.T) {
	// 准备Mock
	mockCollector := &MockMetricsCollector{}

	// 创建服务
	service := NewMonitorService(mockCollector)

	// 创建测试快照
	snapshot := &monitor.MetricsSnapshot{
		ProducedTotal:     100,
		ProducedSuccess:   95,
		ProducedFailed:    5,
		ProducedByTopic:   map[string]int64{"test-topic": 50},
		ConsumedTotal:     90,
		ConsumedSuccess:   85,
		ConsumedFailed:    5,
		ConsumedByTopic:   map[string]int64{"test-topic": 45},
		AvgProduceLatency: 100 * time.Millisecond,
		AvgConsumeLatency: 200 * time.Millisecond,
		Timestamp:         time.Now(),
	}

	// 设置Mock期望
	mockCollector.On("GetMetricsSnapshot").Return(snapshot)

	// 执行测试
	ctx := context.Background()
	stats, err := service.GetTopicStatistics(ctx, "test-topic")

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, stats)
	assert.Equal(t, "test-topic", stats.TopicName)
	assert.Equal(t, int64(50), stats.ProducedTotal)
	assert.Equal(t, int64(45), stats.ConsumedTotal)
	assert.Equal(t, 0.95, stats.SuccessRate) // 95/100
	assert.Equal(t, 0.05, stats.FailureRate) // 5/100
	assert.Equal(t, 100*time.Millisecond, stats.AvgProduceTime)
	assert.Equal(t, 200*time.Millisecond, stats.AvgConsumeTime)

	// 验证Mock调用
	mockCollector.AssertExpectations(t)
}

// TestMonitorService_GetHealthStatus 测试获取系统健康状态
func TestMonitorService_GetHealthStatus(t *testing.T) {
	// 测试健康状态
	t.Run("Healthy Status", func(t *testing.T) {
		// 为每个子测试创建独立的Mock
		mockCollector := &MockMetricsCollector{}
		service := NewMonitorService(mockCollector)
		snapshot := &monitor.MetricsSnapshot{
			ProducedTotal:    100,
			ProducedSuccess:  97, // 97成功
			ProducedFailed:   3,  // 3失败，错误率3%
			ConsumedTotal:    100,
			ConsumedSuccess:  98, // 98成功
			ConsumedFailed:   2,  // 2失败，错误率2%
			ErrorTotal:       5,  // 总错误数
			ConnectionByType: map[string]int64{"redis": 5, "rabbitmq": 5},
			Timestamp:        time.Now(),
		}

		mockCollector.On("GetMetricsSnapshot").Return(snapshot)

		health := service.GetHealthStatus()

		assert.Equal(t, "healthy", health.Status)
		assert.Greater(t, health.Uptime, time.Duration(0))
		assert.Equal(t, int64(200), health.TotalMessages)   // 100 + 100
		assert.InDelta(t, 0.975, health.SuccessRate, 0.001) // (97+98)/200
		assert.InDelta(t, 0.025, health.ErrorRate, 0.001)   // (3+2)/200
		assert.Contains(t, health.QueueStatus, "redis")
		assert.Contains(t, health.QueueStatus, "rabbitmq")
		assert.Equal(t, "connected", health.QueueStatus["redis"])

		mockCollector.AssertExpectations(t)
	})

	// 测试降级状态 (错误率6-10%之间)
	t.Run("Degraded Status", func(t *testing.T) {
		// 为每个子测试创建独立的Mock
		mockCollector := &MockMetricsCollector{}
		service := NewMonitorService(mockCollector)

		snapshot := &monitor.MetricsSnapshot{
			ProducedTotal:    100,
			ProducedSuccess:  92, // 92成功
			ProducedFailed:   8,  // 8失败
			ConsumedTotal:    100,
			ConsumedSuccess:  94, // 94成功
			ConsumedFailed:   6,  // 6失败
			ErrorTotal:       14, // 总错误数
			ConnectionByType: map[string]int64{"redis": 5},
			Timestamp:        time.Now(),
		}

		mockCollector.On("GetMetricsSnapshot").Return(snapshot)

		health := service.GetHealthStatus()

		assert.Equal(t, "degraded", health.Status)
		assert.InDelta(t, 0.07, health.ErrorRate, 0.001) // (8+6)/200 = 14/200 = 0.07 = 7%

		mockCollector.AssertExpectations(t)
	})

	// 测试不健康状态 (错误率>10%)
	t.Run("Unhealthy Status", func(t *testing.T) {
		// 为每个子测试创建独立的Mock
		mockCollector := &MockMetricsCollector{}
		service := NewMonitorService(mockCollector)

		snapshot := &monitor.MetricsSnapshot{
			ProducedTotal:    100,
			ProducedSuccess:  78, // 78成功
			ProducedFailed:   22, // 22失败
			ConsumedTotal:    100,
			ConsumedSuccess:  80, // 80成功
			ConsumedFailed:   20, // 20失败
			ErrorTotal:       42, // 总错误数
			ConnectionByType: map[string]int64{"redis": 5},
			Timestamp:        time.Now(),
		}

		mockCollector.On("GetMetricsSnapshot").Return(snapshot)

		health := service.GetHealthStatus()

		assert.Equal(t, "unhealthy", health.Status)
		assert.InDelta(t, 0.21, health.ErrorRate, 0.001) // (22+20)/200 = 42/200 = 0.21 = 21%

		mockCollector.AssertExpectations(t)
	})
}

// TestMonitorService_RecordError 测试记录错误指标
func TestMonitorService_RecordError(t *testing.T) {
	// 准备Mock
	mockCollector := &MockMetricsCollector{}

	// 创建服务
	service := NewMonitorService(mockCollector).(*DefaultMonitorService)

	errorType := "connection_error"
	topicName := "test-topic"
	details := "connection timeout"

	// 设置Mock期望
	mockCollector.On("RecordError", errorType, topicName, details).Return()

	// 执行测试
	service.RecordError(errorType, topicName, details)

	// 验证错误信息被记录
	assert.Equal(t, "connection_error: connection timeout", service.lastError)
	assert.NotNil(t, service.lastErrorTime)
	assert.True(t, time.Since(*service.lastErrorTime) < time.Second)

	// 验证Mock调用
	mockCollector.AssertExpectations(t)
}

// TestMonitorService_ResetMetrics 测试重置指标
func TestMonitorService_ResetMetrics(t *testing.T) {
	// 准备Mock
	mockCollector := &MockMetricsCollector{}

	// 创建服务
	service := NewMonitorService(mockCollector).(*DefaultMonitorService)

	// 先记录一个错误
	service.lastError = "test error"
	now := time.Now()
	service.lastErrorTime = &now

	// 设置Mock期望
	mockCollector.On("ResetMetrics").Return()

	// 执行测试
	service.ResetMetrics()

	// 验证错误信息被清除
	assert.Empty(t, service.lastError)
	assert.Nil(t, service.lastErrorTime)

	// 验证Mock调用
	mockCollector.AssertExpectations(t)
}

// TestMonitorService_Integration 测试MonitorService与真实MetricsCollector的集成
func TestMonitorService_Integration(t *testing.T) {
	// 使用真实的MetricsCollector
	realCollector := monitor.NewMetricsCollector()
	service := NewMonitorService(realCollector)

	// 记录一些指标
	service.RecordMessageProduced("test-topic", true, 100*time.Millisecond)
	service.RecordMessageProduced("test-topic", false, 150*time.Millisecond)
	service.RecordMessageConsumed("test-topic", "consumer-1", true, 200*time.Millisecond)
	service.RecordQueueConnection("redis", true, 50*time.Millisecond)
	service.RecordError("connection_error", "test-topic", "timeout")

	// 获取指标快照
	snapshot := service.GetMetricsSnapshot()

	// 验证指标
	assert.Equal(t, int64(2), snapshot.ProducedTotal)
	assert.Equal(t, int64(1), snapshot.ProducedSuccess)
	assert.Equal(t, int64(1), snapshot.ProducedFailed)
	assert.Equal(t, int64(2), snapshot.ProducedByTopic["test-topic"])
	assert.Equal(t, int64(1), snapshot.ConsumedTotal)
	assert.Equal(t, int64(1), snapshot.ConsumedSuccess)
	assert.Equal(t, int64(1), snapshot.ConnectionTotal)
	assert.Equal(t, int64(1), snapshot.ErrorTotal)

	// 获取Prometheus指标
	prometheusMetrics := service.GetPrometheusMetrics()
	assert.Contains(t, prometheusMetrics, "messages_produced_total 2")
	assert.Contains(t, prometheusMetrics, "messages_produced_success 1")
	assert.Contains(t, prometheusMetrics, "messages_produced_failed 1")

	// 获取Topic统计
	ctx := context.Background()
	stats, err := service.GetTopicStatistics(ctx, "test-topic")
	assert.NoError(t, err)
	assert.Equal(t, "test-topic", stats.TopicName)
	assert.Equal(t, int64(2), stats.ProducedTotal)
	assert.Equal(t, int64(1), stats.ConsumedTotal)

	// 获取健康状态
	health := service.GetHealthStatus()
	assert.NotEmpty(t, health.Status)
	assert.Greater(t, health.Uptime, time.Duration(0))
}
