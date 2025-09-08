package metrics

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockMetricsCollector 模拟指标收集器
type MockMetricsCollector struct {
	mu     sync.RWMutex
	events []string
}

func (m *MockMetricsCollector) IncrementTaskTotal(labels map[string]string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, "task_total")
}

func (m *MockMetricsCollector) IncrementTaskSuccess(labels map[string]string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, "task_success")
}

func (m *MockMetricsCollector) IncrementTaskFailed(labels map[string]string, errorType string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, "task_failed")
}

func (m *MockMetricsCollector) RecordTaskDuration(duration time.Duration, labels map[string]string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, "task_duration")
}

func (m *MockMetricsCollector) SetActiveTasksGauge(count int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, "active_tasks_gauge")
}

func (m *MockMetricsCollector) SetPendingTasksGauge(count int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, "pending_tasks_gauge")
}

func (m *MockMetricsCollector) IncrementCallbackTotal(url string, method string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, "callback_total")
}

func (m *MockMetricsCollector) IncrementCallbackSuccess(url string, statusCode int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, "callback_success")
}

func (m *MockMetricsCollector) IncrementCallbackTimeout(url string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, "callback_timeout")
}

func (m *MockMetricsCollector) RecordCallbackDuration(duration time.Duration, url string, statusCode int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, "callback_duration")
}

func (m *MockMetricsCollector) RecordCallbackRetries(retryCount int, url string, finalStatus string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, "callback_retries")
}

func (m *MockMetricsCollector) RecordCPUUsage(usage float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, "cpu_usage")
}

func (m *MockMetricsCollector) RecordMemoryUsage(usage float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, "memory_usage")
}

func (m *MockMetricsCollector) RecordGoroutineCount(count int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, "goroutine_count")
}

func (m *MockMetricsCollector) RecordDBConnections(active, idle int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, "db_connections")
}

func (m *MockMetricsCollector) SetRedisConnectionStatus(connected bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, "redis_connection")
}

func (m *MockMetricsCollector) UpdateSystemMetrics(ctx context.Context) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, "system_metrics")
}

func (m *MockMetricsCollector) GetEventCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.events)
}

// TestRealTimeMetricsUpdaterRaceCondition 测试竞态条件修复
func TestRealTimeMetricsUpdaterRaceCondition(t *testing.T) {
	collector := &MockMetricsCollector{}
	updater := NewRealTimeMetricsUpdater(collector, 10, 100*time.Millisecond)

	ctx := context.Background()
	err := updater.Start(ctx)
	require.NoError(t, err)

	// 并发发送事件和停止更新器
	var wg sync.WaitGroup

	// 启动多个goroutine发送事件
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				event := MetricEvent{
					Type:      MetricEventTaskCreated,
					Labels:    map[string]string{"worker": "test"},
					Value:     1,
					Timestamp: time.Now(),
				}
				updater.safeEnqueue(event)
				if j%10 == 0 {
					time.Sleep(1 * time.Millisecond) // 小延迟增加竞争
				}
			}
		}(i)
	}

	// 在发送事件的同时停止更新器
	wg.Add(1)
	go func() {
		defer wg.Done()
		time.Sleep(50 * time.Millisecond) // 让一些事件先发送
		err := updater.Stop()
		assert.NoError(t, err)
	}()

	// 等待所有goroutine完成
	wg.Wait()

	// 验证没有panic，程序能正常结束
	assert.False(t, updater.IsRunning())

	// 多次尝试停止应该是安全的
	err = updater.Stop()
	assert.NoError(t, err)

	err = updater.Stop()
	assert.NoError(t, err)
}

// TestMultipleStartStop 测试多次启动和停止
func TestMultipleStartStop(t *testing.T) {
	collector := &MockMetricsCollector{}
	updater := NewRealTimeMetricsUpdater(collector, 10, 100*time.Millisecond)

	ctx := context.Background()

	// 测试多次启动和停止
	for i := 0; i < 5; i++ {
		err := updater.Start(ctx)
		assert.NoError(t, err)
		assert.True(t, updater.IsRunning())

		// 发送一些事件
		for j := 0; j < 10; j++ {
			event := MetricEvent{
				Type:      MetricEventTaskCreated,
				Labels:    map[string]string{"iteration": string(rune(i))},
				Value:     1,
				Timestamp: time.Now(),
			}
			updater.safeEnqueue(event)
		}

		time.Sleep(50 * time.Millisecond)

		err = updater.Stop()
		assert.NoError(t, err)
		assert.False(t, updater.IsRunning())
	}
}

// TestConcurrentEventPublishing 测试并发事件发布
func TestConcurrentEventPublishing(t *testing.T) {
	collector := &MockMetricsCollector{}
	updater := NewRealTimeMetricsUpdater(collector, 50, 200*time.Millisecond)

	ctx := context.Background()
	err := updater.Start(ctx)
	require.NoError(t, err)

	var wg sync.WaitGroup
	eventCount := 1000

	// 并发发布不同类型的事件
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < eventCount; i++ {
			updater.PublishEvent("task.created", &TaskCreatedEvent{
				BusinessID:  "test-business",
				CallbackURL: "http://test.com/callback",
				Timestamp:   time.Now(),
			})
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < eventCount; i++ {
			updater.PublishEvent("task.completed", &TaskCompletedEvent{
				BusinessID:  "test-business",
				CallbackURL: "http://test.com/callback",
				Duration:    time.Duration(i) * time.Millisecond,
				Timestamp:   time.Now(),
			})
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < eventCount; i++ {
			updater.PublishEvent("callback.executed", &CallbackExecutedEvent{
				URL:        "http://test.com/callback",
				StatusCode: 200,
				Duration:   time.Duration(i) * time.Millisecond,
				Timestamp:  time.Now(),
			})
		}
	}()

	wg.Wait()

	// 等待处理完成
	time.Sleep(500 * time.Millisecond)

	err = updater.Stop()
	assert.NoError(t, err)

	// 验证统计信息
	stats := updater.GetStats()
	t.Logf("Stats: TotalEvents=%d, ProcessedEvents=%d, FailedEvents=%d",
		stats.TotalEvents, stats.ProcessedEvents, stats.FailedEvents)

	assert.Equal(t, int64(eventCount*3), stats.TotalEvents)
	assert.True(t, stats.ProcessedEvents > 0)
}

// TestEventBusRaceCondition 测试事件总线的竞态条件
func TestEventBusRaceCondition(t *testing.T) {
	bus := NewEventBus()

	var handlerCallCount int64
	var mu sync.Mutex

	handler := func(event interface{}) {
		mu.Lock()
		handlerCallCount++
		mu.Unlock()
		time.Sleep(1 * time.Millisecond) // 模拟处理时间
	}

	// 并发订阅和发布
	var wg sync.WaitGroup

	// 订阅事件
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 10; i++ {
			bus.Subscribe("test.event", handler)
		}
	}()

	// 发布事件
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			bus.Publish("test.event", map[string]interface{}{
				"id": i,
			})
		}
	}()

	wg.Wait()

	// 等待所有事件处理器完成
	time.Sleep(200 * time.Millisecond)

	mu.Lock()
	finalCount := handlerCallCount
	mu.Unlock()

	// 应该有事件被处理，具体数量取决于订阅和发布的时序
	assert.True(t, finalCount > 0)
	t.Logf("Handler called %d times", finalCount)
}
