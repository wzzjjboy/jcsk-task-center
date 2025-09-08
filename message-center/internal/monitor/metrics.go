package monitor

import (
	"sync"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// MetricsCollector 指标收集器接口
type MetricsCollector interface {
	// 记录消息生产指标
	RecordMessageProduced(topicName string, success bool, duration time.Duration)

	// 记录消息消费指标
	RecordMessageConsumed(topicName string, consumerName string, success bool, duration time.Duration)

	// 记录队列连接指标
	RecordQueueConnection(driverType string, success bool, duration time.Duration)

	// 记录错误指标
	RecordError(errorType string, topicName string, details string)

	// 获取指标快照
	GetMetricsSnapshot() *MetricsSnapshot

	// 重置指标
	ResetMetrics()
}

// MetricsSnapshot 指标快照
type MetricsSnapshot struct {
	// 消息生产指标
	ProducedTotal   int64            `json:"produced_total"`
	ProducedSuccess int64            `json:"produced_success"`
	ProducedFailed  int64            `json:"produced_failed"`
	ProducedByTopic map[string]int64 `json:"produced_by_topic"`

	// 消息消费指标
	ConsumedTotal   int64            `json:"consumed_total"`
	ConsumedSuccess int64            `json:"consumed_success"`
	ConsumedFailed  int64            `json:"consumed_failed"`
	ConsumedByTopic map[string]int64 `json:"consumed_by_topic"`

	// 队列连接指标
	ConnectionTotal   int64            `json:"connection_total"`
	ConnectionSuccess int64            `json:"connection_success"`
	ConnectionFailed  int64            `json:"connection_failed"`
	ConnectionByType  map[string]int64 `json:"connection_by_type"`

	// 错误指标
	ErrorTotal   int64            `json:"error_total"`
	ErrorByType  map[string]int64 `json:"error_by_type"`
	ErrorByTopic map[string]int64 `json:"error_by_topic"`

	// 性能指标
	AvgProduceLatency time.Duration `json:"avg_produce_latency"`
	AvgConsumeLatency time.Duration `json:"avg_consume_latency"`

	// 时间戳
	Timestamp time.Time `json:"timestamp"`
}

// DefaultMetricsCollector 默认指标收集器实现
type DefaultMetricsCollector struct {
	mu sync.RWMutex

	// 消息生产指标
	producedTotal   int64
	producedSuccess int64
	producedFailed  int64
	producedByTopic map[string]int64

	// 消息消费指标
	consumedTotal   int64
	consumedSuccess int64
	consumedFailed  int64
	consumedByTopic map[string]int64

	// 队列连接指标
	connectionTotal   int64
	connectionSuccess int64
	connectionFailed  int64
	connectionByType  map[string]int64

	// 错误指标
	errorTotal   int64
	errorByType  map[string]int64
	errorByTopic map[string]int64

	// 性能指标
	produceDurations []time.Duration
	consumeDurations []time.Duration

	// 启动时间
	startTime time.Time
}

// NewMetricsCollector 创建指标收集器
func NewMetricsCollector() MetricsCollector {
	return &DefaultMetricsCollector{
		producedByTopic:  make(map[string]int64),
		consumedByTopic:  make(map[string]int64),
		connectionByType: make(map[string]int64),
		errorByType:      make(map[string]int64),
		errorByTopic:     make(map[string]int64),
		produceDurations: make([]time.Duration, 0),
		consumeDurations: make([]time.Duration, 0),
		startTime:        time.Now(),
	}
}

// RecordMessageProduced 记录消息生产指标
func (c *DefaultMetricsCollector) RecordMessageProduced(topicName string, success bool, duration time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.producedTotal++
	if success {
		c.producedSuccess++
	} else {
		c.producedFailed++
	}

	c.producedByTopic[topicName]++
	c.produceDurations = append(c.produceDurations, duration)

	// 保持最近1000个样本
	if len(c.produceDurations) > 1000 {
		c.produceDurations = c.produceDurations[1:]
	}

	logx.Infof("message produced: topic=%s, success=%v, duration=%v", topicName, success, duration)
}

// RecordMessageConsumed 记录消息消费指标
func (c *DefaultMetricsCollector) RecordMessageConsumed(topicName string, consumerName string, success bool, duration time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.consumedTotal++
	if success {
		c.consumedSuccess++
	} else {
		c.consumedFailed++
	}

	c.consumedByTopic[topicName]++
	c.consumeDurations = append(c.consumeDurations, duration)

	// 保持最近1000个样本
	if len(c.consumeDurations) > 1000 {
		c.consumeDurations = c.consumeDurations[1:]
	}

	logx.Infof("message consumed: topic=%s, consumer=%s, success=%v, duration=%v",
		topicName, consumerName, success, duration)
}

// RecordQueueConnection 记录队列连接指标
func (c *DefaultMetricsCollector) RecordQueueConnection(driverType string, success bool, duration time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.connectionTotal++
	if success {
		c.connectionSuccess++
	} else {
		c.connectionFailed++
	}

	c.connectionByType[driverType]++

	logx.Infof("queue connection: driver=%s, success=%v, duration=%v", driverType, success, duration)
}

// RecordError 记录错误指标
func (c *DefaultMetricsCollector) RecordError(errorType string, topicName string, details string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.errorTotal++
	c.errorByType[errorType]++
	if topicName != "" {
		c.errorByTopic[topicName]++
	}

	logx.Errorf("error recorded: type=%s, topic=%s, details=%s", errorType, topicName, details)
}

// GetMetricsSnapshot 获取指标快照
func (c *DefaultMetricsCollector) GetMetricsSnapshot() *MetricsSnapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()

	snapshot := &MetricsSnapshot{
		ProducedTotal:     c.producedTotal,
		ProducedSuccess:   c.producedSuccess,
		ProducedFailed:    c.producedFailed,
		ProducedByTopic:   make(map[string]int64),
		ConsumedTotal:     c.consumedTotal,
		ConsumedSuccess:   c.consumedSuccess,
		ConsumedFailed:    c.consumedFailed,
		ConsumedByTopic:   make(map[string]int64),
		ConnectionTotal:   c.connectionTotal,
		ConnectionSuccess: c.connectionSuccess,
		ConnectionFailed:  c.connectionFailed,
		ConnectionByType:  make(map[string]int64),
		ErrorTotal:        c.errorTotal,
		ErrorByType:       make(map[string]int64),
		ErrorByTopic:      make(map[string]int64),
		Timestamp:         time.Now(),
	}

	// 复制map数据
	for k, v := range c.producedByTopic {
		snapshot.ProducedByTopic[k] = v
	}
	for k, v := range c.consumedByTopic {
		snapshot.ConsumedByTopic[k] = v
	}
	for k, v := range c.connectionByType {
		snapshot.ConnectionByType[k] = v
	}
	for k, v := range c.errorByType {
		snapshot.ErrorByType[k] = v
	}
	for k, v := range c.errorByTopic {
		snapshot.ErrorByTopic[k] = v
	}

	// 计算平均延迟
	if len(c.produceDurations) > 0 {
		var total time.Duration
		for _, d := range c.produceDurations {
			total += d
		}
		snapshot.AvgProduceLatency = total / time.Duration(len(c.produceDurations))
	}

	if len(c.consumeDurations) > 0 {
		var total time.Duration
		for _, d := range c.consumeDurations {
			total += d
		}
		snapshot.AvgConsumeLatency = total / time.Duration(len(c.consumeDurations))
	}

	return snapshot
}

// ResetMetrics 重置指标
func (c *DefaultMetricsCollector) ResetMetrics() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.producedTotal = 0
	c.producedSuccess = 0
	c.producedFailed = 0
	c.producedByTopic = make(map[string]int64)

	c.consumedTotal = 0
	c.consumedSuccess = 0
	c.consumedFailed = 0
	c.consumedByTopic = make(map[string]int64)

	c.connectionTotal = 0
	c.connectionSuccess = 0
	c.connectionFailed = 0
	c.connectionByType = make(map[string]int64)

	c.errorTotal = 0
	c.errorByType = make(map[string]int64)
	c.errorByTopic = make(map[string]int64)

	c.produceDurations = make([]time.Duration, 0)
	c.consumeDurations = make([]time.Duration, 0)

	c.startTime = time.Now()

	logx.Info("metrics reset")
}
