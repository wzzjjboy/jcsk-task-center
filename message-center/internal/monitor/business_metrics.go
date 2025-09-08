package monitor

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"sync"
	"time"

	"message-center/internal/model"

	"github.com/zeromicro/go-zero/core/logx"
)

// BusinessMetricsCollector 业务指标收集器
type BusinessMetricsCollector interface {
	// 获取业务指标快照
	GetBusinessMetricsSnapshot(ctx context.Context) (*BusinessMetricsSnapshot, error)

	// 刷新指标数据
	RefreshMetrics(ctx context.Context) error
}

// BusinessMetricsSnapshot 业务指标快照
type BusinessMetricsSnapshot struct {
	// Topic相关指标
	ActiveTopics   int64 `json:"active_topics"`
	InactiveTopics int64 `json:"inactive_topics"`
	TotalTopics    int64 `json:"total_topics"`

	// Consumer相关指标
	ActiveConsumers   int64 `json:"active_consumers"`
	InactiveConsumers int64 `json:"inactive_consumers"`
	TotalConsumers    int64 `json:"total_consumers"`

	// 消息相关指标
	PendingMessages    int64 `json:"pending_messages"`
	ProcessingMessages int64 `json:"processing_messages"`
	FailedMessages     int64 `json:"failed_messages"`
	RetryingMessages   int64 `json:"retrying_messages"`

	// 延时任务指标
	PendingDelayTasks   int64 `json:"pending_delay_tasks"`
	ExecutedDelayTasks  int64 `json:"executed_delay_tasks"`
	CancelledDelayTasks int64 `json:"cancelled_delay_tasks"`

	// 性能指标
	AverageProcessTime   time.Duration `json:"average_process_time"`
	AverageRetryInterval time.Duration `json:"average_retry_interval"`
	MaxRetryCount        int64         `json:"max_retry_count"`

	// 时间戳
	Timestamp time.Time `json:"timestamp"`
}

// DefaultBusinessMetricsCollector 默认业务指标收集器实现
type DefaultBusinessMetricsCollector struct {
	topicsModel               model.TopicsModel
	consumersModel            model.ConsumersModel
	messagesModel             model.MessagesModel
	messageProcessStatusModel model.MessageProcessStatusModel
	messageLogsModel          model.MessageLogsModel
	delayTasksModel           model.DelayTasksModel

	// 缓存的指标数据
	cache           *BusinessMetricsSnapshot
	cacheMu         sync.RWMutex
	lastRefresh     time.Time
	refreshInterval time.Duration
}

// NewBusinessMetricsCollector 创建业务指标收集器
func NewBusinessMetricsCollector(
	topicsModel model.TopicsModel,
	consumersModel model.ConsumersModel,
	messagesModel model.MessagesModel,
	messageProcessStatusModel model.MessageProcessStatusModel,
	messageLogsModel model.MessageLogsModel,
	delayTasksModel model.DelayTasksModel,
) BusinessMetricsCollector {
	return &DefaultBusinessMetricsCollector{
		topicsModel:               topicsModel,
		consumersModel:            consumersModel,
		messagesModel:             messagesModel,
		messageProcessStatusModel: messageProcessStatusModel,
		messageLogsModel:          messageLogsModel,
		delayTasksModel:           delayTasksModel,
		refreshInterval:           5 * time.Minute, // 5分钟刷新一次
	}
}

// GetBusinessMetricsSnapshot 获取业务指标快照
func (c *DefaultBusinessMetricsCollector) GetBusinessMetricsSnapshot(ctx context.Context) (*BusinessMetricsSnapshot, error) {
	c.cacheMu.RLock()
	defer c.cacheMu.RUnlock()

	// 如果缓存过期或不存在，需要刷新
	if c.cache == nil || time.Since(c.lastRefresh) > c.refreshInterval {
		c.cacheMu.RUnlock()
		err := c.RefreshMetrics(ctx)
		c.cacheMu.RLock()
		if err != nil {
			return nil, err
		}
	}

	// 返回缓存的副本
	if c.cache == nil {
		return &BusinessMetricsSnapshot{Timestamp: time.Now()}, nil
	}

	snapshot := *c.cache
	return &snapshot, nil
}

// RefreshMetrics 刷新指标数据
func (c *DefaultBusinessMetricsCollector) RefreshMetrics(ctx context.Context) error {
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()

	snapshot := &BusinessMetricsSnapshot{
		Timestamp: time.Now(),
	}

	// 收集Topic指标
	if err := c.collectTopicMetrics(ctx, snapshot); err != nil {
		logx.Errorf("collect topic metrics failed: %v", err)
	}

	// 收集Consumer指标
	if err := c.collectConsumerMetrics(ctx, snapshot); err != nil {
		logx.Errorf("collect consumer metrics failed: %v", err)
	}

	// 收集消息指标
	if err := c.collectMessageMetrics(ctx, snapshot); err != nil {
		logx.Errorf("collect message metrics failed: %v", err)
	}

	// 收集延时任务指标
	if err := c.collectDelayTaskMetrics(ctx, snapshot); err != nil {
		logx.Errorf("collect delay task metrics failed: %v", err)
	}

	// 收集性能指标
	if err := c.collectPerformanceMetrics(ctx, snapshot); err != nil {
		logx.Errorf("collect performance metrics failed: %v", err)
	}

	c.cache = snapshot
	c.lastRefresh = time.Now()

	logx.Infof("business metrics refreshed: topics=%d, consumers=%d, pending_messages=%d",
		snapshot.TotalTopics, snapshot.TotalConsumers, snapshot.PendingMessages)

	return nil
}

// collectTopicMetrics 收集Topic指标
func (c *DefaultBusinessMetricsCollector) collectTopicMetrics(ctx context.Context, snapshot *BusinessMetricsSnapshot) error {
	// 查询活跃Topic数量
	activeTopics, err := c.topicsModel.CountByStatus(ctx, "active")
	if err != nil && err != model.ErrNotFound {
		return err
	}
	snapshot.ActiveTopics = activeTopics

	// 查询非活跃Topic数量
	inactiveTopics, err := c.topicsModel.CountByStatus(ctx, "inactive")
	if err != nil && err != model.ErrNotFound {
		return err
	}
	snapshot.InactiveTopics = inactiveTopics

	snapshot.TotalTopics = snapshot.ActiveTopics + snapshot.InactiveTopics

	return nil
}

// collectConsumerMetrics 收集Consumer指标
func (c *DefaultBusinessMetricsCollector) collectConsumerMetrics(ctx context.Context, snapshot *BusinessMetricsSnapshot) error {
	// 查询活跃Consumer数量
	activeConsumers, err := c.consumersModel.CountByStatus(ctx, "active")
	if err != nil && err != model.ErrNotFound {
		return err
	}
	snapshot.ActiveConsumers = activeConsumers

	// 查询非活跃Consumer数量
	inactiveConsumers, err := c.consumersModel.CountByStatus(ctx, "inactive")
	if err != nil && err != model.ErrNotFound {
		return err
	}
	snapshot.InactiveConsumers = inactiveConsumers

	snapshot.TotalConsumers = snapshot.ActiveConsumers + snapshot.InactiveConsumers

	return nil
}

// collectMessageMetrics 收集消息指标
func (c *DefaultBusinessMetricsCollector) collectMessageMetrics(ctx context.Context, snapshot *BusinessMetricsSnapshot) error {
	// 查询未ACK的消息数量
	unackedMessages, err := c.messageProcessStatusModel.CountUnacked(ctx)
	if err != nil && err != model.ErrNotFound {
		return err
	}
	snapshot.PendingMessages = unackedMessages

	// 查询处理中的消息数量
	processingMessages, err := c.messageLogsModel.CountByStatus(ctx, "pending")
	if err != nil && err != model.ErrNotFound {
		return err
	}
	snapshot.ProcessingMessages = processingMessages

	// 查询失败的消息数量
	failedMessages, err := c.messageLogsModel.CountByStatus(ctx, "failed")
	if err != nil && err != model.ErrNotFound {
		return err
	}
	snapshot.FailedMessages = failedMessages

	// 查询重试中的消息数量
	retryingMessages, err := c.messageLogsModel.CountByStatus(ctx, "retry")
	if err != nil && err != model.ErrNotFound {
		return err
	}
	snapshot.RetryingMessages = retryingMessages

	return nil
}

// collectDelayTaskMetrics 收集延时任务指标
func (c *DefaultBusinessMetricsCollector) collectDelayTaskMetrics(ctx context.Context, snapshot *BusinessMetricsSnapshot) error {
	// 查询待执行的延时任务数量
	pendingTasks, err := c.delayTasksModel.CountByStatus(ctx, "pending")
	if err != nil && err != model.ErrNotFound {
		return err
	}
	snapshot.PendingDelayTasks = pendingTasks

	// 查询已执行的延时任务数量（最近24小时）
	since := time.Now().Add(-24 * time.Hour)
	executedTasks, err := c.delayTasksModel.CountByStatusSince(ctx, "executed", since)
	if err != nil && err != model.ErrNotFound {
		return err
	}
	snapshot.ExecutedDelayTasks = executedTasks

	// 查询已取消的延时任务数量（最近24小时）
	cancelledTasks, err := c.delayTasksModel.CountByStatusSince(ctx, "cancelled", since)
	if err != nil && err != model.ErrNotFound {
		return err
	}
	snapshot.CancelledDelayTasks = cancelledTasks

	return nil
}

// collectPerformanceMetrics 收集性能指标
func (c *DefaultBusinessMetricsCollector) collectPerformanceMetrics(ctx context.Context, snapshot *BusinessMetricsSnapshot) error {
	// 计算平均处理时间（毫秒）
	avgProcessTimeMs, err := c.messageLogsModel.GetAverageProcessTime(ctx)
	if err != nil && err != model.ErrNotFound && err != sql.ErrNoRows {
		return err
	}
	// 转换为time.Duration（从毫秒转换）
	snapshot.AverageProcessTime = time.Duration(avgProcessTimeMs) * time.Millisecond

	// 计算平均重试间隔（秒）
	avgRetryIntervalSec, err := c.delayTasksModel.GetAverageRetryInterval(ctx)
	if err != nil && err != model.ErrNotFound && err != sql.ErrNoRows {
		return err
	}
	// 转换为time.Duration（从秒转换）
	snapshot.AverageRetryInterval = time.Duration(avgRetryIntervalSec) * time.Second

	// 查询最大重试次数
	maxRetryCount, err := c.messageLogsModel.GetMaxRetryCount(ctx)
	if err != nil && err != model.ErrNotFound && err != sql.ErrNoRows {
		return err
	}
	snapshot.MaxRetryCount = maxRetryCount

	return nil
}

// FormatBusinessMetricsForPrometheus 格式化业务指标为Prometheus格式
func FormatBusinessMetricsForPrometheus(snapshot *BusinessMetricsSnapshot) string {
	var metrics strings.Builder

	// Topic指标
	metrics.WriteString("# HELP message_center_topics_active Number of active topics\n")
	metrics.WriteString("# TYPE message_center_topics_active gauge\n")
	metrics.WriteString(fmt.Sprintf("message_center_topics_active %d\n", snapshot.ActiveTopics))

	metrics.WriteString("# HELP message_center_topics_inactive Number of inactive topics\n")
	metrics.WriteString("# TYPE message_center_topics_inactive gauge\n")
	metrics.WriteString(fmt.Sprintf("message_center_topics_inactive %d\n", snapshot.InactiveTopics))

	metrics.WriteString("# HELP message_center_topics_total Total number of topics\n")
	metrics.WriteString("# TYPE message_center_topics_total gauge\n")
	metrics.WriteString(fmt.Sprintf("message_center_topics_total %d\n", snapshot.TotalTopics))

	// Consumer指标
	metrics.WriteString("# HELP message_center_consumers_active Number of active consumers\n")
	metrics.WriteString("# TYPE message_center_consumers_active gauge\n")
	metrics.WriteString(fmt.Sprintf("message_center_consumers_active %d\n", snapshot.ActiveConsumers))

	metrics.WriteString("# HELP message_center_consumers_total Total number of consumers\n")
	metrics.WriteString("# TYPE message_center_consumers_total gauge\n")
	metrics.WriteString(fmt.Sprintf("message_center_consumers_total %d\n", snapshot.TotalConsumers))

	// 消息指标
	metrics.WriteString("# HELP message_center_messages_pending Number of pending messages\n")
	metrics.WriteString("# TYPE message_center_messages_pending gauge\n")
	metrics.WriteString(fmt.Sprintf("message_center_messages_pending %d\n", snapshot.PendingMessages))

	metrics.WriteString("# HELP message_center_messages_processing Number of processing messages\n")
	metrics.WriteString("# TYPE message_center_messages_processing gauge\n")
	metrics.WriteString(fmt.Sprintf("message_center_messages_processing %d\n", snapshot.ProcessingMessages))

	metrics.WriteString("# HELP message_center_messages_failed Number of failed messages\n")
	metrics.WriteString("# TYPE message_center_messages_failed gauge\n")
	metrics.WriteString(fmt.Sprintf("message_center_messages_failed %d\n", snapshot.FailedMessages))

	metrics.WriteString("# HELP message_center_messages_retrying Number of retrying messages\n")
	metrics.WriteString("# TYPE message_center_messages_retrying gauge\n")
	metrics.WriteString(fmt.Sprintf("message_center_messages_retrying %d\n", snapshot.RetryingMessages))

	// 延时任务指标
	metrics.WriteString("# HELP message_center_delay_tasks_pending Number of pending delay tasks\n")
	metrics.WriteString("# TYPE message_center_delay_tasks_pending gauge\n")
	metrics.WriteString(fmt.Sprintf("message_center_delay_tasks_pending %d\n", snapshot.PendingDelayTasks))

	metrics.WriteString("# HELP message_center_delay_tasks_executed Number of executed delay tasks in last 24h\n")
	metrics.WriteString("# TYPE message_center_delay_tasks_executed gauge\n")
	metrics.WriteString(fmt.Sprintf("message_center_delay_tasks_executed %d\n", snapshot.ExecutedDelayTasks))

	// 性能指标
	metrics.WriteString("# HELP message_center_average_process_time_seconds Average message process time in seconds\n")
	metrics.WriteString("# TYPE message_center_average_process_time_seconds gauge\n")
	metrics.WriteString(fmt.Sprintf("message_center_average_process_time_seconds %f\n", snapshot.AverageProcessTime.Seconds()))

	metrics.WriteString("# HELP message_center_max_retry_count Maximum retry count\n")
	metrics.WriteString("# TYPE message_center_max_retry_count gauge\n")
	metrics.WriteString(fmt.Sprintf("message_center_max_retry_count %d\n", snapshot.MaxRetryCount))

	return metrics.String()
}
