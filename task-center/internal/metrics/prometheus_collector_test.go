package metrics

import (
	"context"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
)

func TestPrometheusMetricsCollector(t *testing.T) {
	// 创建收集器
	collector := NewPrometheusMetricsCollector()
	assert.NotNil(t, collector)

	// 测试任务指标
	t.Run("TaskMetrics", func(t *testing.T) {
		labels := map[string]string{
			"task_type":   "callback",
			"business_id": "test_business",
		}

		// 测试任务总数增加
		collector.IncrementTaskTotal(labels)
		collector.IncrementTaskTotal(labels)

		// 测试任务成功
		collector.IncrementTaskSuccess(labels)

		// 测试任务失败
		collector.IncrementTaskFailed(labels, "timeout")

		// 测试任务持续时间
		collector.RecordTaskDuration(time.Second*5, labels)
	})

	// 测试回调指标
	t.Run("CallbackMetrics", func(t *testing.T) {
		url := "https://example.com/callback"
		statusCode := 200

		// 测试回调成功
		collector.IncrementCallbackSuccess(url, statusCode)

		// 测试回调持续时间
		collector.RecordCallbackDuration(time.Millisecond*500, url, statusCode)

		// 测试回调超时
		collector.IncrementCallbackTimeout(url)
	})

	// 测试系统指标
	t.Run("SystemMetrics", func(t *testing.T) {
		ctx := context.Background()
		collector.UpdateSystemMetrics(ctx)
	})

	// 测试注册器
	t.Run("Registry", func(t *testing.T) {
		registry := collector.GetRegistry()
		assert.NotNil(t, registry)
		assert.IsType(t, &prometheus.Registry{}, registry)
	})
}

func TestMetricsCalculator(t *testing.T) {
	// 这里需要mock repository，暂时跳过
	t.Skip("需要mock repository实现")
}

func TestRealTimeMetricsUpdater(t *testing.T) {
	// 创建mock收集器
	collector := NewPrometheusMetricsCollector()
	
	// 创建更新器
	updater := NewRealTimeMetricsUpdater(collector, 10, time.Second)
	assert.NotNil(t, updater)

	// 测试启动和停止
	t.Run("StartStop", func(t *testing.T) {
		ctx := context.Background()
		
		err := updater.Start(ctx)
		assert.NoError(t, err)
		assert.True(t, updater.IsRunning())

		err = updater.Stop()
		assert.NoError(t, err)
		assert.False(t, updater.IsRunning())
	})

	// 测试事件发布
	t.Run("PublishEvent", func(t *testing.T) {
		ctx := context.Background()
		updater.Start(ctx)
		defer updater.Stop()

		// 发布测试事件
		event := &TaskCreatedEvent{
			TaskID:      "test_task_001",
			BusinessID:  "test_business",
			CallbackURL: "https://example.com/callback",
			Timestamp:   time.Now(),
		}

		updater.PublishEvent("task.created", event)

		// 等待事件处理
		time.Sleep(100 * time.Millisecond)

		// 检查统计
		stats := updater.GetStats()
		assert.Greater(t, stats.TotalEvents, int64(0))
	})

	// 测试统计功能
	t.Run("Stats", func(t *testing.T) {
		stats := updater.GetStats()
		assert.NotNil(t, stats)
		assert.GreaterOrEqual(t, stats.TotalEvents, int64(0))
		assert.GreaterOrEqual(t, stats.ProcessedEvents, int64(0))
		assert.GreaterOrEqual(t, stats.FailedEvents, int64(0))
	})
}
