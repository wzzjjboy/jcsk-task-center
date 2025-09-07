package service

import (
	"context"
	"message-center/driver"
	"message-center/internal/model"
	"message-center/internal/types"
)

// ProducerService 生产者服务接口
type ProducerService interface {
	// 发布消息
	PublishMessage(ctx context.Context, req *types.PublishMessageRequest) (*types.PublishMessageResponse, error)
	
	// 获取队列状态
	GetQueueStatus(ctx context.Context, topicName string) (*driver.QueueStatus, error)
}

// ConsumerService 消费者服务接口
type ConsumerService interface {
	// 启动Topic消费者
	StartTopicConsumer(ctx context.Context, topicName string) error
	
	// 处理Topic消息
	HandleTopicMessage(ctx context.Context, topicName string, message *driver.Message) error
	
	// 处理重试回调
	HandleRetryCallback(ctx context.Context, callback *types.RetryCallbackRequest) error
	
	// 调用业务消费者
	CallBusinessConsumer(ctx context.Context, consumer *model.Consumers, message *driver.Message) (*CallbackResponse, error)
	
	// 检查消息是否可以ACK
	CheckMessageAckable(ctx context.Context, messageID string) (bool, error)
	
	// 向底层队列发送ACK确认
	AckMessage(ctx context.Context, topicName string, messageID string) error
}

// TopicService Topic管理服务接口
type TopicService interface {
	// 创建Topic
	CreateTopic(ctx context.Context, req *types.CreateTopicRequest) (*types.TopicResponse, error)
	
	// 更新Topic
	UpdateTopic(ctx context.Context, id string, req *types.UpdateTopicRequest) (*types.TopicResponse, error)
	
	// 获取Topic详情
	GetTopic(ctx context.Context, id string) (*types.TopicResponse, error)
	
	// 获取Topic列表
	ListTopics(ctx context.Context, req *types.PageRequest) (*types.ListTopicsResponse, error)
	
	// 删除Topic
	DeleteTopic(ctx context.Context, id string) error
	
	// 注册消费者
	RegisterConsumer(ctx context.Context, req *types.RegisterConsumerRequest) (*types.ConsumerResponse, error)
	
	// 更新消费者
	UpdateConsumer(ctx context.Context, id string, req *types.UpdateConsumerRequest) (*types.ConsumerResponse, error)
	
	// 获取消费者详情
	GetConsumer(ctx context.Context, id string) (*types.ConsumerResponse, error)
	
	// 获取消费者列表
	ListConsumers(ctx context.Context, req *types.PageRequest) (*types.ListConsumersResponse, error)
	
	// 注销消费者
	UnregisterConsumer(ctx context.Context, id string) error
	
	// 获取Topic的消费者列表
	GetTopicConsumers(ctx context.Context, topicID string, req *types.PageRequest) (*types.ListConsumersResponse, error)
}

// MonitorService 监控服务接口
type MonitorService interface {
	// 健康检查
	HealthCheck(ctx context.Context) (*types.HealthResponse, error)
	
	// 获取监控指标
	GetMetrics(ctx context.Context) (string, error)
	
	// 记录消息生产指标
	RecordProducedMessage(topicName string, success bool)
	
	// 记录消息消费指标
	RecordConsumedMessage(topicName string, success bool, duration int64)
	
	// 记录消息失败指标
	RecordFailedMessage(topicName string, errorType string)
	
	// 获取生产消息数量
	GetProducedMessageCount(topicName string) int64
	
	// 获取消费消息数量
	GetConsumedMessageCount(topicName string) int64
	
	// 获取失败率
	GetFailureRate(topicName string) float64
}

// CleanupService 数据清理服务接口
type CleanupService interface {
	// 获取清理配置
	GetCleanupConfigs(ctx context.Context) (*types.ListCleanupConfigsResponse, error)
	
	// 更新清理配置
	UpdateCleanupConfig(ctx context.Context, req *types.CleanupConfigRequest) error
	
	// 手动触发清理
	TriggerCleanup(ctx context.Context, dataType string) error
	
	// 获取清理统计
	GetCleanupStats(ctx context.Context) (*types.ListCleanupStatsResponse, error)
	
	// 执行定时清理
	ExecuteScheduledCleanup(ctx context.Context) error
}

// CallbackResponse 业务消费者回调响应
type CallbackResponse struct {
	Success    bool   `json:"success"`
	NeedRetry  bool   `json:"need_retry"`   // 当success=false时，是否需要重试
	Message    string `json:"message"`      // 响应消息
	RetryAfter int    `json:"retry_after"`  // 建议重试间隔(秒)，可选
}

// DelayTaskClient 延时任务客户端接口
type DelayTaskClient interface {
	// 创建延时任务
	CreateDelayTask(ctx context.Context, task *DelayTask) error
	
	// 取消延时任务
	CancelDelayTask(ctx context.Context, taskID string) error
	
	// 处理延时任务回调
	HandleCallback(ctx context.Context, callback *TaskCallback) error
}

// DelayTask 延时任务
type DelayTask struct {
	ID          string `json:"id"`
	MessageID   string `json:"message_id"`
	ConsumerID  string `json:"consumer_id"`
	ScheduledAt int64  `json:"scheduled_at"` // Unix时间戳
	RetryCount  int    `json:"retry_count"`
	TaskType    string `json:"task_type"`
}

// TaskCallback 延时任务回调
type TaskCallback struct {
	TaskID     string `json:"task_id"`
	MessageID  string `json:"message_id"`
	ConsumerID string `json:"consumer_id"`
	RetryCount int    `json:"retry_count"`
}

// AlertService 告警服务接口
type AlertService interface {
	// 发送告警
	SendAlert(ctx context.Context, alertType string, message string, details map[string]interface{}) error
	
	// 发送队列连接失败告警
	SendQueueConnectionFailedAlert(ctx context.Context, queueType string, err error) error
	
	// 发送高失败率告警
	SendHighFailureRateAlert(ctx context.Context, topicName string, failureRate float64) error
	
	// 发送系统资源告警
	SendSystemResourceAlert(ctx context.Context, resourceType string, usage float64) error
}

// ServiceContext 服务上下文
type ServiceContext struct {
	ProducerService ProducerService
	ConsumerService ConsumerService
	TopicService    TopicService
	MonitorService  MonitorService
	CleanupService  CleanupService
	AlertService    AlertService
	DelayTaskClient DelayTaskClient
}

// NewServiceContext 创建服务上下文
func NewServiceContext() *ServiceContext {
	return &ServiceContext{
		// TODO: 初始化各个服务实例
	}
}
