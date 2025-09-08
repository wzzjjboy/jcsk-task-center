package service

import (
	"context"
	"fmt"
	"time"

	"message-center/internal/errors"
	"message-center/internal/model"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
)

// DelayTaskService 延时任务服务接口
type DelayTaskService interface {
	// 创建延时重试任务
	CreateRetryTask(ctx context.Context, req *CreateRetryTaskRequest) (*DelayTaskResponse, error)

	// 取消延时任务
	CancelDelayTask(ctx context.Context, taskID string) error

	// 获取延时任务详情
	GetDelayTask(ctx context.Context, taskID string) (*DelayTaskResponse, error)

	// 获取延时任务列表
	ListDelayTasks(ctx context.Context, req *ListDelayTasksRequest) (*ListDelayTasksResponse, error)

	// 处理延时任务回调
	HandleTaskCallback(ctx context.Context, callback *TaskCallbackRequest) error

	// 清理过期任务
	CleanupExpiredTasks(ctx context.Context, retentionDays int) (int64, error)
}

// CreateRetryTaskRequest 创建重试任务请求
type CreateRetryTaskRequest struct {
	MessageID   string            `json:"message_id"`
	ConsumerID  string            `json:"consumer_id"`
	TopicID     string            `json:"topic_id"`
	RetryCount  int               `json:"retry_count"`
	ScheduledAt time.Time         `json:"scheduled_at"`
	TaskData    map[string]string `json:"task_data,omitempty"`
}

// DelayTaskResponse 延时任务响应
type DelayTaskResponse struct {
	ID             string     `json:"id"`
	MessageID      string     `json:"message_id"`
	ConsumerID     string     `json:"consumer_id"`
	TaskType       string     `json:"task_type"`
	ScheduledAt    time.Time  `json:"scheduled_at"`
	ExecutedAt     *time.Time `json:"executed_at,omitempty"`
	Status         string     `json:"status"`
	ExternalTaskID string     `json:"external_task_id,omitempty"`
	RetryCount     int        `json:"retry_count"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// ListDelayTasksRequest 获取延时任务列表请求
type ListDelayTasksRequest struct {
	MessageID  string `form:"message_id,optional"`
	ConsumerID string `form:"consumer_id,optional"`
	Status     string `form:"status,optional"`
	Page       int    `form:"page,default=1"`
	PageSize   int    `form:"page_size,default=10"`
}

// ListDelayTasksResponse 延时任务列表响应
type ListDelayTasksResponse struct {
	Tasks []DelayTaskResponse `json:"tasks"`
	Total int64               `json:"total"`
	Page  int                 `json:"page"`
	Size  int                 `json:"size"`
}

// TaskCallbackRequest 任务回调请求
type TaskCallbackRequest struct {
	TaskID         string            `json:"task_id"`
	ExternalTaskID string            `json:"external_task_id"`
	Status         string            `json:"status"` // executed, failed, cancelled
	ExecutedAt     time.Time         `json:"executed_at"`
	ErrorMessage   string            `json:"error_message,omitempty"`
	TaskData       map[string]string `json:"task_data,omitempty"`
}

// DelayTaskClient 第三方延时任务系统客户端接口
type DelayTaskClient interface {
	// 创建延时任务
	CreateTask(ctx context.Context, task *ExternalDelayTask) (*ExternalTaskResponse, error)

	// 取消延时任务
	CancelTask(ctx context.Context, taskID string) error

	// 获取任务状态
	GetTaskStatus(ctx context.Context, taskID string) (*ExternalTaskStatus, error)
}

// ExternalDelayTask 外部延时任务
type ExternalDelayTask struct {
	ID          string            `json:"id"`
	ScheduledAt time.Time         `json:"scheduled_at"`
	CallbackURL string            `json:"callback_url"`
	TaskData    map[string]string `json:"task_data"`
	RetryPolicy *RetryPolicy      `json:"retry_policy,omitempty"`
}

// ExternalTaskResponse 外部任务响应
type ExternalTaskResponse struct {
	TaskID    string    `json:"task_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// ExternalTaskStatus 外部任务状态
type ExternalTaskStatus struct {
	TaskID      string     `json:"task_id"`
	Status      string     `json:"status"`
	ScheduledAt time.Time  `json:"scheduled_at"`
	ExecutedAt  *time.Time `json:"executed_at,omitempty"`
	ErrorMsg    string     `json:"error_msg,omitempty"`
}

// RetryPolicy 重试策略
type RetryPolicy struct {
	MaxRetries int           `json:"max_retries"`
	Interval   time.Duration `json:"interval"`
}

// DefaultDelayTaskService 默认延时任务服务实现
type DefaultDelayTaskService struct {
	delayTasksModel model.DelayTasksModel
	topicsModel     model.TopicsModel
	consumersModel  model.ConsumersModel
	messagesModel   model.MessagesModel
	delayTaskClient DelayTaskClient
	callbackBaseURL string
}

// NewDelayTaskService 创建延时任务服务
func NewDelayTaskService(
	delayTasksModel model.DelayTasksModel,
	topicsModel model.TopicsModel,
	consumersModel model.ConsumersModel,
	messagesModel model.MessagesModel,
	delayTaskClient DelayTaskClient,
	callbackBaseURL string,
) DelayTaskService {
	return &DefaultDelayTaskService{
		delayTasksModel: delayTasksModel,
		topicsModel:     topicsModel,
		consumersModel:  consumersModel,
		messagesModel:   messagesModel,
		delayTaskClient: delayTaskClient,
		callbackBaseURL: callbackBaseURL,
	}
}

// CreateRetryTask 创建延时重试任务
func (s *DefaultDelayTaskService) CreateRetryTask(ctx context.Context, req *CreateRetryTaskRequest) (*DelayTaskResponse, error) {
	// 验证消息和消费者是否存在
	_, err := s.messagesModel.FindOne(ctx, req.MessageID)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, fmt.Errorf("message not found: %s", req.MessageID)
		}
		return nil, fmt.Errorf("find message failed: %w", err)
	}

	consumer, err := s.consumersModel.FindOne(ctx, req.ConsumerID)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, fmt.Errorf("consumer not found: %s", req.ConsumerID)
		}
		return nil, fmt.Errorf("find consumer failed: %w", err)
	}

	// 验证消费者是否属于该Topic
	if consumer.TopicId != req.TopicID {
		return nil, fmt.Errorf("consumer %s does not belong to topic %s", req.ConsumerID, req.TopicID)
	}

	// 创建延时任务记录
	taskID := uuid.New().String()
	now := time.Now()

	delayTask := &model.DelayTasks{
		Id:          taskID,
		MessageId:   req.MessageID,
		ConsumerId:  req.ConsumerID,
		TaskType:    "retry",
		ScheduledAt: req.ScheduledAt,
		Status:      "pending",
		RetryCount:  int64(req.RetryCount),
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	// 准备任务数据
	taskData := make(map[string]string)
	if req.TaskData != nil {
		taskData = req.TaskData
	}
	taskData["message_id"] = req.MessageID
	taskData["consumer_id"] = req.ConsumerID
	taskData["topic_id"] = req.TopicID
	taskData["retry_count"] = fmt.Sprintf("%d", req.RetryCount)

	// 调用第三方延时任务系统
	externalTask := &ExternalDelayTask{
		ID:          taskID,
		ScheduledAt: req.ScheduledAt,
		CallbackURL: fmt.Sprintf("%s/api/v1/internal/retry-callback", s.callbackBaseURL),
		TaskData:    taskData,
		RetryPolicy: &RetryPolicy{
			MaxRetries: 3,
			Interval:   30 * time.Second,
		},
	}

	externalResp, err := s.delayTaskClient.CreateTask(ctx, externalTask)
	if err != nil {
		logx.Errorf("create external delay task failed: %v", err)
		return nil, fmt.Errorf("create external delay task failed: %w", err)
	}

	// 更新外部任务ID
	delayTask.ExternalTaskId.String = externalResp.TaskID
	delayTask.ExternalTaskId.Valid = true

	// 保存到数据库
	_, err = s.delayTasksModel.Insert(ctx, delayTask)
	if err != nil {
		// 尝试取消外部任务
		if cancelErr := s.delayTaskClient.CancelTask(ctx, externalResp.TaskID); cancelErr != nil {
			logx.Errorf("cancel external task failed: %v", cancelErr)
		}
		return nil, fmt.Errorf("insert delay task failed: %w", err)
	}

	logx.Infof("delay task created: id=%s, message_id=%s, consumer_id=%s, scheduled_at=%v",
		taskID, req.MessageID, req.ConsumerID, req.ScheduledAt)

	return s.convertToResponse(delayTask), nil
}

// CancelDelayTask 取消延时任务
func (s *DefaultDelayTaskService) CancelDelayTask(ctx context.Context, taskID string) error {
	// 查找任务
	task, err := s.delayTasksModel.FindOne(ctx, taskID)
	if err != nil {
		if err == model.ErrNotFound {
			return errors.DelayTaskNotFoundError(taskID)
		}
		return errors.WrapError(err, errors.ErrCodeDelayTaskNotFound, "find delay task failed")
	}

	// 检查任务状态
	if task.Status != "pending" {
		return errors.NewBusinessError(errors.ErrCodeDelayTaskInvalidStatus, "task cannot be cancelled", "current status: "+task.Status)
	}

	// 取消外部任务
	if task.ExternalTaskId.Valid && task.ExternalTaskId.String != "" {
		err = s.delayTaskClient.CancelTask(ctx, task.ExternalTaskId.String)
		if err != nil {
			logx.Errorf("cancel external task failed: %v", err)
			// 继续执行，更新本地状态
		}
	}

	// 更新任务状态
	task.Status = "cancelled"
	task.UpdatedAt = time.Now()

	err = s.delayTasksModel.Update(ctx, task)
	if err != nil {
		return fmt.Errorf("update delay task failed: %w", err)
	}

	logx.Infof("delay task cancelled: id=%s", taskID)
	return nil
}

// GetDelayTask 获取延时任务详情
func (s *DefaultDelayTaskService) GetDelayTask(ctx context.Context, taskID string) (*DelayTaskResponse, error) {
	task, err := s.delayTasksModel.FindOne(ctx, taskID)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, fmt.Errorf("delay task not found: %s", taskID)
		}
		return nil, fmt.Errorf("find delay task failed: %w", err)
	}

	return s.convertToResponse(task), nil
}

// ListDelayTasks 获取延时任务列表
func (s *DefaultDelayTaskService) ListDelayTasks(ctx context.Context, req *ListDelayTasksRequest) (*ListDelayTasksResponse, error) {
	// 构建查询条件
	conditions := make(map[string]interface{})
	if req.MessageID != "" {
		conditions["message_id"] = req.MessageID
	}
	if req.ConsumerID != "" {
		conditions["consumer_id"] = req.ConsumerID
	}
	if req.Status != "" {
		conditions["status"] = req.Status
	}

	// 计算偏移量
	offset := (req.Page - 1) * req.PageSize

	// 查询任务列表
	tasks, total, err := s.delayTasksModel.FindWithConditions(ctx, conditions, offset, req.PageSize)
	if err != nil {
		return nil, fmt.Errorf("find delay tasks failed: %w", err)
	}

	// 转换为响应格式
	taskResponses := make([]DelayTaskResponse, len(tasks))
	for i, task := range tasks {
		taskResponses[i] = *s.convertToResponse(task)
	}

	return &ListDelayTasksResponse{
		Tasks: taskResponses,
		Total: total,
		Page:  req.Page,
		Size:  len(taskResponses),
	}, nil
}

// HandleTaskCallback 处理延时任务回调
func (s *DefaultDelayTaskService) HandleTaskCallback(ctx context.Context, callback *TaskCallbackRequest) error {
	// 查找任务
	task, err := s.delayTasksModel.FindOneByExternalTaskId(ctx, callback.ExternalTaskID)
	if err != nil {
		return fmt.Errorf("find delay task by external id failed: %w", err)
	}

	// 更新任务状态
	task.Status = callback.Status
	task.UpdatedAt = time.Now()

	if callback.Status == "executed" {
		task.ExecutedAt.Time = callback.ExecutedAt
		task.ExecutedAt.Valid = true
	}

	err = s.delayTasksModel.Update(ctx, task)
	if err != nil {
		return fmt.Errorf("update delay task failed: %w", err)
	}

	logx.Infof("delay task callback handled: id=%s, external_id=%s, status=%s",
		task.Id, callback.ExternalTaskID, callback.Status)

	return nil
}

// CleanupExpiredTasks 清理过期任务
func (s *DefaultDelayTaskService) CleanupExpiredTasks(ctx context.Context, retentionDays int) (int64, error) {
	cutoffTime := time.Now().AddDate(0, 0, -retentionDays)

	// 批量删除过期任务
	batchSize := 1000
	deletedCount, err := s.delayTasksModel.DeleteExpiredTasks(ctx, cutoffTime, batchSize)
	if err != nil {
		return 0, fmt.Errorf("delete expired tasks failed: %w", err)
	}

	logx.Infof("cleaned up expired delay tasks: count=%d, cutoff_time=%v", deletedCount, cutoffTime)
	return deletedCount, nil
}

// convertToResponse 转换为响应格式
func (s *DefaultDelayTaskService) convertToResponse(task *model.DelayTasks) *DelayTaskResponse {
	resp := &DelayTaskResponse{
		ID:          task.Id,
		MessageID:   task.MessageId,
		ConsumerID:  task.ConsumerId,
		TaskType:    task.TaskType,
		ScheduledAt: task.ScheduledAt,
		Status:      task.Status,
		RetryCount:  int(task.RetryCount),
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}

	if task.ExternalTaskId.Valid {
		resp.ExternalTaskID = task.ExternalTaskId.String
	}

	if task.ExecutedAt.Valid {
		resp.ExecutedAt = &task.ExecutedAt.Time
	}

	return resp
}
