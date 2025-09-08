package monitor

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestMetricsCollector_RecordMessageProduced 测试记录消息生产指标
func TestMetricsCollector_RecordMessageProduced(t *testing.T) {
	collector := NewMetricsCollector()

	// 记录成功的消息
	collector.RecordMessageProduced("test-topic", true, 100*time.Millisecond)
	collector.RecordMessageProduced("test-topic", true, 200*time.Millisecond)
	collector.RecordMessageProduced("test-topic", false, 50*time.Millisecond)

	// 获取指标快照
	snapshot := collector.GetMetricsSnapshot()

	// 验证指标
	assert.Equal(t, int64(3), snapshot.ProducedTotal)
	assert.Equal(t, int64(2), snapshot.ProducedSuccess)
	assert.Equal(t, int64(1), snapshot.ProducedFailed)
	assert.Equal(t, int64(3), snapshot.ProducedByTopic["test-topic"])
	assert.True(t, snapshot.AvgProduceLatency > 0)
}

// TestMetricsCollector_RecordMessageConsumed 测试记录消息消费指标
func TestMetricsCollector_RecordMessageConsumed(t *testing.T) {
	collector := NewMetricsCollector()

	// 记录消费指标
	collector.RecordMessageConsumed("test-topic", "consumer1", true, 150*time.Millisecond)
	collector.RecordMessageConsumed("test-topic", "consumer2", false, 300*time.Millisecond)

	// 获取指标快照
	snapshot := collector.GetMetricsSnapshot()

	// 验证指标
	assert.Equal(t, int64(2), snapshot.ConsumedTotal)
	assert.Equal(t, int64(1), snapshot.ConsumedSuccess)
	assert.Equal(t, int64(1), snapshot.ConsumedFailed)
	assert.Equal(t, int64(2), snapshot.ConsumedByTopic["test-topic"])
	assert.True(t, snapshot.AvgConsumeLatency > 0)
}

// TestMetricsCollector_RecordQueueConnection 测试记录队列连接指标
func TestMetricsCollector_RecordQueueConnection(t *testing.T) {
	collector := NewMetricsCollector()

	// 记录连接指标
	collector.RecordQueueConnection("rabbitmq", true, 50*time.Millisecond)
	collector.RecordQueueConnection("kafka", false, 100*time.Millisecond)
	collector.RecordQueueConnection("rabbitmq", true, 75*time.Millisecond)

	// 获取指标快照
	snapshot := collector.GetMetricsSnapshot()

	// 验证指标
	assert.Equal(t, int64(3), snapshot.ConnectionTotal)
	assert.Equal(t, int64(2), snapshot.ConnectionSuccess)
	assert.Equal(t, int64(1), snapshot.ConnectionFailed)
	assert.Equal(t, int64(2), snapshot.ConnectionByType["rabbitmq"])
	assert.Equal(t, int64(1), snapshot.ConnectionByType["kafka"])
}

// TestMetricsCollector_RecordError 测试记录错误指标
func TestMetricsCollector_RecordError(t *testing.T) {
	collector := NewMetricsCollector()

	// 记录错误指标
	collector.RecordError("validation_error", "test-topic", "invalid content")
	collector.RecordError("connection_error", "test-topic", "connection failed")
	collector.RecordError("validation_error", "another-topic", "missing field")

	// 获取指标快照
	snapshot := collector.GetMetricsSnapshot()

	// 验证指标
	assert.Equal(t, int64(3), snapshot.ErrorTotal)
	assert.Equal(t, int64(2), snapshot.ErrorByType["validation_error"])
	assert.Equal(t, int64(1), snapshot.ErrorByType["connection_error"])
	assert.Equal(t, int64(2), snapshot.ErrorByTopic["test-topic"])
	assert.Equal(t, int64(1), snapshot.ErrorByTopic["another-topic"])
}

// TestMetricsCollector_ResetMetrics 测试重置指标
func TestMetricsCollector_ResetMetrics(t *testing.T) {
	collector := NewMetricsCollector()

	// 记录一些指标
	collector.RecordMessageProduced("test-topic", true, 100*time.Millisecond)
	collector.RecordError("test_error", "test-topic", "test details")

	// 验证指标存在
	snapshot := collector.GetMetricsSnapshot()
	assert.Equal(t, int64(1), snapshot.ProducedTotal)
	assert.Equal(t, int64(1), snapshot.ErrorTotal)

	// 重置指标
	collector.ResetMetrics()

	// 验证指标已重置
	snapshot = collector.GetMetricsSnapshot()
	assert.Equal(t, int64(0), snapshot.ProducedTotal)
	assert.Equal(t, int64(0), snapshot.ErrorTotal)
	assert.Empty(t, snapshot.ProducedByTopic)
	assert.Empty(t, snapshot.ErrorByType)
}

// TestMetricsCollector_LatencyCalculation 测试延迟计算
func TestMetricsCollector_LatencyCalculation(t *testing.T) {
	collector := NewMetricsCollector()

	// 记录不同延迟的消息
	durations := []time.Duration{
		100 * time.Millisecond,
		200 * time.Millisecond,
		300 * time.Millisecond,
	}

	for _, d := range durations {
		collector.RecordMessageProduced("test-topic", true, d)
	}

	// 获取指标快照
	snapshot := collector.GetMetricsSnapshot()

	// 验证平均延迟计算
	expectedAvg := (100 + 200 + 300) / 3 * time.Millisecond
	assert.Equal(t, expectedAvg, snapshot.AvgProduceLatency)
}

// TestMetricsCollector_ConcurrentAccess 测试并发访问
func TestMetricsCollector_ConcurrentAccess(t *testing.T) {
	collector := NewMetricsCollector()

	// 并发记录指标
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(id int) {
			for j := 0; j < 100; j++ {
				collector.RecordMessageProduced("test-topic", true, time.Millisecond)
				collector.RecordError("test_error", "test-topic", "test")
			}
			done <- true
		}(i)
	}

	// 等待所有goroutine完成
	for i := 0; i < 10; i++ {
		<-done
	}

	// 验证指标
	snapshot := collector.GetMetricsSnapshot()
	assert.Equal(t, int64(1000), snapshot.ProducedTotal)
	assert.Equal(t, int64(1000), snapshot.ErrorTotal)
}

// TestMetricsCollector_LargeDurationSample 测试大量延迟样本
func TestMetricsCollector_LargeDurationSample(t *testing.T) {
	collector := NewMetricsCollector()

	// 记录超过1000个样本
	for i := 0; i < 1500; i++ {
		collector.RecordMessageProduced("test-topic", true, time.Duration(i)*time.Millisecond)
	}

	// 获取指标快照
	snapshot := collector.GetMetricsSnapshot()

	// 验证总数正确
	assert.Equal(t, int64(1500), snapshot.ProducedTotal)
	
	// 验证平均延迟计算（应该基于最近1000个样本）
	assert.True(t, snapshot.AvgProduceLatency > 0)
}

// BenchmarkMetricsCollector_RecordMessageProduced 性能测试
func BenchmarkMetricsCollector_RecordMessageProduced(b *testing.B) {
	collector := NewMetricsCollector()
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		collector.RecordMessageProduced("test-topic", true, time.Millisecond)
	}
}

// BenchmarkMetricsCollector_GetMetricsSnapshot 性能测试
func BenchmarkMetricsCollector_GetMetricsSnapshot(b *testing.B) {
	collector := NewMetricsCollector()
	
	// 预先记录一些指标
	for i := 0; i < 1000; i++ {
		collector.RecordMessageProduced("test-topic", true, time.Millisecond)
		collector.RecordError("test_error", "test-topic", "test")
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		collector.GetMetricsSnapshot()
	}
}
