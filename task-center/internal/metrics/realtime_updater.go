package metrics

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// RealTimeMetricsUpdater 实时指标更新器
type RealTimeMetricsUpdater struct {
	collector     MetricsCollector
	eventBus      *EventBus
	updateQueue   chan MetricEvent
	batchSize     int
	flushInterval time.Duration
	running       bool
	closed        bool
	mu            sync.RWMutex
	ctx           context.Context
	cancel        context.CancelFunc
	stats         *UpdaterStats
	errorHandler  ErrorHandler
	wg            sync.WaitGroup // 添加WaitGroup用于同步goroutine
	once          sync.Once      // 确保只关闭一次
}

// UpdaterStats 更新器统计
type UpdaterStats struct {
	TotalEvents     int64     `json:"total_events"`
	ProcessedEvents int64     `json:"processed_events"`
	FailedEvents    int64     `json:"failed_events"`
	QueueSize       int       `json:"queue_size"`
	LastUpdate      time.Time `json:"last_update"`
	mu              sync.RWMutex
}

// ErrorHandler 错误处理器
type ErrorHandler func(err error, event MetricEvent)

// EventBus 事件总线
type EventBus struct {
	subscribers map[string][]EventHandler
	mu          sync.RWMutex
}

// EventHandler 事件处理器
type EventHandler func(event interface{})

// NewRealTimeMetricsUpdater 创建实时指标更新器
func NewRealTimeMetricsUpdater(collector MetricsCollector, batchSize int, flushInterval time.Duration) *RealTimeMetricsUpdater {
	ctx, cancel := context.WithCancel(context.Background())

	return &RealTimeMetricsUpdater{
		collector:     collector,
		eventBus:      NewEventBus(),
		updateQueue:   make(chan MetricEvent, 1000), // 缓冲队列
		batchSize:     batchSize,
		flushInterval: flushInterval,
		ctx:           ctx,
		cancel:        cancel,
		stats:         &UpdaterStats{},
		errorHandler:  defaultErrorHandler,
	}
}

// NewRealTimeMetricsUpdaterWithOptions 创建带选项的实时指标更新器
func NewRealTimeMetricsUpdaterWithOptions(collector MetricsCollector, options *UpdaterOptions) *RealTimeMetricsUpdater {
	if options == nil {
		options = &UpdaterOptions{
			BatchSize:     100,
			FlushInterval: 5 * time.Second,
			QueueSize:     1000,
		}
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &RealTimeMetricsUpdater{
		collector:     collector,
		eventBus:      NewEventBus(),
		updateQueue:   make(chan MetricEvent, options.QueueSize),
		batchSize:     options.BatchSize,
		flushInterval: options.FlushInterval,
		ctx:           ctx,
		cancel:        cancel,
		stats:         &UpdaterStats{},
		errorHandler:  options.ErrorHandler,
	}
}

// UpdaterOptions 更新器选项
type UpdaterOptions struct {
	BatchSize     int
	FlushInterval time.Duration
	QueueSize     int
	ErrorHandler  ErrorHandler
}

// defaultErrorHandler 默认错误处理器
func defaultErrorHandler(err error, event MetricEvent) {
	logx.Errorf("Failed to process metric event %s: %v", event.Type, err)
}

// NewEventBus 创建事件总线
func NewEventBus() *EventBus {
	return &EventBus{
		subscribers: make(map[string][]EventHandler),
	}
}

// Start 启动实时更新器
func (u *RealTimeMetricsUpdater) Start(ctx context.Context) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	if u.running {
		return nil
	}

	// 订阅业务事件
	u.eventBus.Subscribe("task.created", u.handleTaskCreated)
	u.eventBus.Subscribe("task.completed", u.handleTaskCompleted)
	u.eventBus.Subscribe("task.failed", u.handleTaskFailed)
	u.eventBus.Subscribe("task.cancelled", u.handleTaskCancelled)
	u.eventBus.Subscribe("callback.executed", u.handleCallbackExecuted)
	u.eventBus.Subscribe("callback.timeout", u.handleCallbackTimeout)
	u.eventBus.Subscribe("callback.retry", u.handleCallbackRetry)

	// 启动批量处理协程
	u.wg.Add(1)
	go u.processBatch()

	// 启动定时刷新协程
	u.wg.Add(1)
	go u.periodicFlush()

	u.running = true
	logx.Info("RealTime metrics updater started")

	return nil
}

// Stop 停止实时更新器
func (u *RealTimeMetricsUpdater) Stop() error {
	u.mu.Lock()
	if !u.running {
		u.mu.Unlock()
		return nil
	}

	u.running = false
	u.closed = true
	u.mu.Unlock()

	// 先取消上下文，停止所有的goroutine
	u.cancel()

	// 等待所有goroutine安全退出
	u.wg.Wait()

	// 使用sync.Once确保channel只关闭一次
	u.once.Do(func() {
		close(u.updateQueue)
	})

	logx.Info("RealTime metrics updater stopped")
	return nil
}

// PublishEvent 发布事件
func (u *RealTimeMetricsUpdater) PublishEvent(eventType string, event interface{}) {
	u.stats.incrementTotalEvents()
	u.eventBus.Publish(eventType, event)
}

// safeEnqueue 安全地将事件加入队列
func (u *RealTimeMetricsUpdater) safeEnqueue(event MetricEvent) {
	defer func() {
		if r := recover(); r != nil {
			u.stats.incrementFailedEvents()
			logx.Errorf("Failed to enqueue metric event: %v", r)
		}
	}()

	// 在锁保护下检查状态并尝试发送
	u.mu.RLock()
	defer u.mu.RUnlock()

	if !u.running || u.closed {
		u.stats.incrementFailedEvents()
		return
	}

	// 使用非阻塞发送，避免在关闭过程中阻塞
	select {
	case u.updateQueue <- event:
		// 成功入队
	default:
		// 队列满了，丢弃事件
		u.stats.incrementFailedEvents()
		logx.Error("Metric event queue is full, dropping event")
	}
}

// processBatch 批量处理指标事件
func (u *RealTimeMetricsUpdater) processBatch() {
	defer u.wg.Done() // 确保在退出时调用Done

	batch := make([]MetricEvent, 0, u.batchSize)
	ticker := time.NewTicker(u.flushInterval)
	defer ticker.Stop()

	for {
		select {
		case event, ok := <-u.updateQueue:
			if !ok {
				// 队列已关闭，处理剩余事件
				if len(batch) > 0 {
					u.processBatchEvents(batch)
				}
				return
			}

			batch = append(batch, event)

			// 达到批量大小，立即处理
			if len(batch) >= u.batchSize {
				u.processBatchEvents(batch)
				batch = batch[:0] // 重置切片
			}

		case <-ticker.C:
			// 定时刷新
			if len(batch) > 0 {
				u.processBatchEvents(batch)
				batch = batch[:0] // 重置切片
			}

		case <-u.ctx.Done():
			// 上下文取消，处理剩余事件
			if len(batch) > 0 {
				u.processBatchEvents(batch)
			}
			return
		}
	}
}

// processBatchEvents 处理批量事件
func (u *RealTimeMetricsUpdater) processBatchEvents(events []MetricEvent) {
	for _, event := range events {
		if err := u.processMetricEvent(event); err != nil {
			u.stats.incrementFailedEvents()
			if u.errorHandler != nil {
				u.errorHandler(err, event)
			}
		} else {
			u.stats.incrementProcessedEvents()
		}
	}
	u.stats.updateLastUpdate()
}

// processMetricEvent 处理单个指标事件
func (u *RealTimeMetricsUpdater) processMetricEvent(event MetricEvent) error {
	defer func() {
		if r := recover(); r != nil {
			logx.Errorf("Panic in processMetricEvent: %v", r)
		}
	}()

	switch event.Type {
	case MetricEventTaskCreated:
		u.collector.IncrementTaskTotal(event.Labels)
	case MetricEventTaskCompleted:
		u.collector.IncrementTaskSuccess(event.Labels)
		if duration, ok := event.Metadata["duration"].(time.Duration); ok {
			u.collector.RecordTaskDuration(duration, event.Labels)
		}
	case MetricEventTaskFailed:
		errorType := "unknown"
		if et, ok := event.Metadata["error_type"].(string); ok {
			errorType = et
		}
		u.collector.IncrementTaskFailed(event.Labels, errorType)
	case MetricEventCallbackEnd:
		if url, ok := event.Metadata["url"].(string); ok {
			if statusCode, ok := event.Metadata["status_code"].(int); ok {
				u.collector.IncrementCallbackSuccess(url, statusCode)
				if duration, ok := event.Metadata["duration"].(time.Duration); ok {
					u.collector.RecordCallbackDuration(duration, url, statusCode)
				}
			}
		}
	case MetricEventCallbackTimeout:
		if url, ok := event.Metadata["url"].(string); ok {
			u.collector.IncrementCallbackTimeout(url)
		}
	default:
		return fmt.Errorf("unknown metric event type: %s", event.Type)
	}

	return nil
}

// periodicFlush 定期刷新系统指标
func (u *RealTimeMetricsUpdater) periodicFlush() {
	defer u.wg.Done() // 确保在退出时调用Done

	ticker := time.NewTicker(30 * time.Second) // 每30秒更新一次系统指标
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			u.collector.UpdateSystemMetrics(u.ctx)
		case <-u.ctx.Done():
			return
		}
	}
}

// 事件处理器

// handleTaskCreated 处理任务创建事件
func (u *RealTimeMetricsUpdater) handleTaskCreated(event interface{}) {
	if taskEvent, ok := event.(*TaskCreatedEvent); ok {
		labels := map[string]string{
			"task_type":     "callback",
			"business_id":   taskEvent.BusinessID,
			"callback_host": extractHost(taskEvent.CallbackURL),
		}

		u.safeEnqueue(MetricEvent{
			Type:      MetricEventTaskCreated,
			Labels:    labels,
			Value:     1,
			Timestamp: taskEvent.Timestamp,
		})
	}
}

// handleTaskCompleted 处理任务完成事件
func (u *RealTimeMetricsUpdater) handleTaskCompleted(event interface{}) {
	if taskEvent, ok := event.(*TaskCompletedEvent); ok {
		labels := map[string]string{
			"task_type":     "callback",
			"business_id":   taskEvent.BusinessID,
			"callback_host": extractHost(taskEvent.CallbackURL),
			"status":        "completed",
		}

		u.safeEnqueue(MetricEvent{
			Type:      MetricEventTaskCompleted,
			Labels:    labels,
			Value:     1,
			Timestamp: taskEvent.Timestamp,
			Metadata: map[string]interface{}{
				"duration": taskEvent.Duration,
			},
		})
	}
}

// handleTaskFailed 处理任务失败事件
func (u *RealTimeMetricsUpdater) handleTaskFailed(event interface{}) {
	if taskEvent, ok := event.(*TaskFailedEvent); ok {
		labels := map[string]string{
			"task_type":     "callback",
			"business_id":   taskEvent.BusinessID,
			"callback_host": extractHost(taskEvent.CallbackURL),
		}

		u.safeEnqueue(MetricEvent{
			Type:      MetricEventTaskFailed,
			Labels:    labels,
			Value:     1,
			Timestamp: taskEvent.Timestamp,
			Metadata: map[string]interface{}{
				"error_type": taskEvent.ErrorType,
			},
		})
	}
}

// handleTaskCancelled 处理任务取消事件
func (u *RealTimeMetricsUpdater) handleTaskCancelled(event interface{}) {
	// 任务取消事件处理逻辑
}

// handleCallbackExecuted 处理回调执行事件
func (u *RealTimeMetricsUpdater) handleCallbackExecuted(event interface{}) {
	if callbackEvent, ok := event.(*CallbackExecutedEvent); ok {
		u.safeEnqueue(MetricEvent{
			Type:      MetricEventCallbackEnd,
			Timestamp: callbackEvent.Timestamp,
			Metadata: map[string]interface{}{
				"url":         callbackEvent.URL,
				"status_code": callbackEvent.StatusCode,
				"duration":    callbackEvent.Duration,
			},
		})
	}
}

// handleCallbackTimeout 处理回调超时事件
func (u *RealTimeMetricsUpdater) handleCallbackTimeout(event interface{}) {
	if timeoutEvent, ok := event.(*CallbackTimeoutEvent); ok {
		u.safeEnqueue(MetricEvent{
			Type:      MetricEventCallbackTimeout,
			Timestamp: timeoutEvent.Timestamp,
			Metadata: map[string]interface{}{
				"url": timeoutEvent.URL,
			},
		})
	}
}

// handleCallbackRetry 处理回调重试事件
func (u *RealTimeMetricsUpdater) handleCallbackRetry(event interface{}) {
	// 回调重试事件处理逻辑
}

// Subscribe 订阅事件
func (bus *EventBus) Subscribe(eventType string, handler EventHandler) {
	bus.mu.Lock()
	defer bus.mu.Unlock()

	bus.subscribers[eventType] = append(bus.subscribers[eventType], handler)
}

// Publish 发布事件
func (bus *EventBus) Publish(eventType string, event interface{}) {
	bus.mu.RLock()
	handlers := make([]EventHandler, len(bus.subscribers[eventType]))
	copy(handlers, bus.subscribers[eventType])
	bus.mu.RUnlock()

	for _, handler := range handlers {
		go func(h EventHandler) {
			defer func() {
				if r := recover(); r != nil {
					logx.Errorf("Event handler panic: %v", r)
				}
			}()
			h(event)
		}(handler) // 异步处理，传递handler副本
	}
}

// UpdaterStats 方法

// incrementTotalEvents 增加总事件数
func (s *UpdaterStats) incrementTotalEvents() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.TotalEvents++
}

// incrementProcessedEvents 增加已处理事件数
func (s *UpdaterStats) incrementProcessedEvents() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ProcessedEvents++
}

// incrementFailedEvents 增加失败事件数
func (s *UpdaterStats) incrementFailedEvents() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.FailedEvents++
}

// updateQueueSize 更新队列大小
func (s *UpdaterStats) updateQueueSize(size int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.QueueSize = size
}

// updateLastUpdate 更新最后更新时间
func (s *UpdaterStats) updateLastUpdate() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.LastUpdate = time.Now()
}

// GetStats 获取统计信息副本
func (s *UpdaterStats) GetStats() UpdaterStats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return UpdaterStats{
		TotalEvents:     s.TotalEvents,
		ProcessedEvents: s.ProcessedEvents,
		FailedEvents:    s.FailedEvents,
		QueueSize:       s.QueueSize,
		LastUpdate:      s.LastUpdate,
	}
}

// RealTimeMetricsUpdater 额外方法

// GetStats 获取更新器统计
func (u *RealTimeMetricsUpdater) GetStats() UpdaterStats {
	u.mu.RLock()
	defer u.mu.RUnlock()

	stats := u.stats.GetStats()
	stats.QueueSize = len(u.updateQueue)
	return stats
}

// SetErrorHandler 设置错误处理器
func (u *RealTimeMetricsUpdater) SetErrorHandler(handler ErrorHandler) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.errorHandler = handler
}

// IsRunning 检查是否正在运行
func (u *RealTimeMetricsUpdater) IsRunning() bool {
	u.mu.RLock()
	defer u.mu.RUnlock()
	return u.running
}

// GetQueueSize 获取当前队列大小
func (u *RealTimeMetricsUpdater) GetQueueSize() int {
	return len(u.updateQueue)
}

// GetQueueCapacity 获取队列容量
func (u *RealTimeMetricsUpdater) GetQueueCapacity() int {
	return cap(u.updateQueue)
}
