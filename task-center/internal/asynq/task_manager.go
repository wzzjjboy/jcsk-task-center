package asynq

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"task-center/internal/config"
	"task-center/internal/model"

	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/logx"
)

// TaskType 任务类型常量
const (
	TypeCallbackTask = "callback:execute"
)

// CallbackTaskPayload 回调任务载荷
type CallbackTaskPayload struct {
	TaskID      string          `json:"task_id"`
	CallbackURL string          `json:"callback_url"`
	HTTPMethod  string          `json:"http_method"`
	Headers     model.JSONMap   `json:"headers"`
	Payload     json.RawMessage `json:"payload"`
	Timeout     time.Duration   `json:"timeout"`
	RetryCount  int             `json:"retry_count"`
	MaxRetries  int             `json:"max_retries"`
}

// AsynqTaskManager Asynq任务管理器接口
type AsynqTaskManager interface {
	EnqueueTask(ctx context.Context, task *model.Task, opts ...asynq.Option) (*asynq.TaskInfo, error)
	CancelTask(ctx context.Context, taskID string) error
	GetTaskInfo(ctx context.Context, taskID string) (*asynq.TaskInfo, error)
	ListTasks(ctx context.Context, queue string) ([]*asynq.TaskInfo, error)
	Close() error
}

// asynqTaskManagerImpl Asynq任务管理器实现
type asynqTaskManagerImpl struct {
	client    *asynq.Client
	inspector *asynq.Inspector
	config    config.AsynqConfig
}

// NewAsynqTaskManager 创建Asynq任务管理器
func NewAsynqTaskManager(redisClient *redis.Client, cfg config.AsynqConfig) (AsynqTaskManager, error) {
	// 创建Redis连接选项
	redisOpt := asynq.RedisClientOpt{
		Addr:     redisClient.Options().Addr,
		Password: redisClient.Options().Password,
		DB:       redisClient.Options().DB,
	}

	// 创建Asynq客户端
	client := asynq.NewClient(redisOpt)

	// 创建Asynq检查器
	inspector := asynq.NewInspector(redisOpt)

	logx.Info("Asynq task manager initialized successfully")

	return &asynqTaskManagerImpl{
		client:    client,
		inspector: inspector,
		config:    cfg,
	}, nil
}

// EnqueueTask 将任务加入队列
func (m *asynqTaskManagerImpl) EnqueueTask(ctx context.Context, task *model.Task, opts ...asynq.Option) (*asynq.TaskInfo, error) {
	// 创建任务载荷
	payload := &CallbackTaskPayload{
		TaskID:      task.ID,
		CallbackURL: task.CallbackURL,
		HTTPMethod:  task.HTTPMethod,
		Headers:     task.RequestHeaders,
		Payload:     task.Payload.RawMessage,
		Timeout:     time.Duration(task.Timeout) * time.Millisecond,
		RetryCount:  task.CurrentRetry,
		MaxRetries:  task.MaxRetries,
	}

	// 序列化载荷
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal task payload: %w", err)
	}

	// 创建Asynq任务
	asynqTask := asynq.NewTask(TypeCallbackTask, payloadBytes)

	// 设置默认选项
	defaultOpts := []asynq.Option{
		asynq.MaxRetry(task.MaxRetries),
		asynq.Queue("callback"),
		asynq.TaskID(task.ID),
	}

	// 如果有执行时间，设置延时执行
	if task.ExecuteAt != nil {
		defaultOpts = append(defaultOpts, asynq.ProcessAt(*task.ExecuteAt))
	}

	// 合并用户提供的选项
	allOpts := append(defaultOpts, opts...)

	// 提交任务到队列
	info, err := m.client.EnqueueContext(ctx, asynqTask, allOpts...)
	if err != nil {
		return nil, fmt.Errorf("failed to enqueue task: %w", err)
	}

	logx.Infof("Task enqueued successfully: %s (Asynq ID: %s)", task.ID, info.ID)
	return info, nil
}

// CancelTask 取消任务
func (m *asynqTaskManagerImpl) CancelTask(ctx context.Context, taskID string) error {
	// 尝试从所有队列中取消任务
	queues := []string{"callback", "default", "low"}

	for _, queue := range queues {
		err := m.inspector.CancelProcessing(taskID)
		if err == nil {
			logx.Infof("Task cancelled successfully: %s", taskID)
			return nil
		}

		// 如果任务在待处理队列中
		err = m.inspector.DeleteTask(queue, taskID)
		if err == nil {
			logx.Infof("Pending task deleted successfully: %s", taskID)
			return nil
		}
	}

	// 如果在所有队列中都没找到，可能任务已经完成或不存在
	logx.Infof("Task not found in any queue for cancellation: %s", taskID)
	return fmt.Errorf("task not found: %s", taskID)
}

// GetTaskInfo 获取任务信息
func (m *asynqTaskManagerImpl) GetTaskInfo(ctx context.Context, taskID string) (*asynq.TaskInfo, error) {
	// 尝试从所有队列中查找任务
	queues := []string{"callback", "default", "low"}

	for _, queue := range queues {
		// 检查待处理任务
		pending, err := m.inspector.ListPendingTasks(queue)
		if err == nil {
			for _, task := range pending {
				if task.ID == taskID {
					return task, nil
				}
			}
		}

		// 检查活跃任务
		active, err := m.inspector.ListActiveTasks(queue)
		if err == nil {
			for _, task := range active {
				if task.ID == taskID {
					return task, nil
				}
			}
		}

		// 检查重试任务
		retry, err := m.inspector.ListRetryTasks(queue)
		if err == nil {
			for _, task := range retry {
				if task.ID == taskID {
					return task, nil
				}
			}
		}

		// 检查已完成任务
		completed, err := m.inspector.ListCompletedTasks(queue)
		if err == nil {
			for _, task := range completed {
				if task.ID == taskID {
					return task, nil
				}
			}
		}
	}

	return nil, fmt.Errorf("task not found: %s", taskID)
}

// ListTasks 列出指定队列的任务
func (m *asynqTaskManagerImpl) ListTasks(ctx context.Context, queue string) ([]*asynq.TaskInfo, error) {
	var allTasks []*asynq.TaskInfo

	// 获取待处理任务
	pending, err := m.inspector.ListPendingTasks(queue)
	if err != nil {
		logx.Errorf("Failed to list pending tasks: %v", err)
	} else {
		allTasks = append(allTasks, pending...)
	}

	// 获取活跃任务
	active, err := m.inspector.ListActiveTasks(queue)
	if err != nil {
		logx.Errorf("Failed to list active tasks: %v", err)
	} else {
		allTasks = append(allTasks, active...)
	}

	// 获取重试任务
	retry, err := m.inspector.ListRetryTasks(queue)
	if err != nil {
		logx.Errorf("Failed to list retry tasks: %v", err)
	} else {
		allTasks = append(allTasks, retry...)
	}

	return allTasks, nil
}

// Close 关闭Asynq客户端
func (m *asynqTaskManagerImpl) Close() error {
	var errs []error

	if err := m.client.Close(); err != nil {
		errs = append(errs, fmt.Errorf("failed to close client: %w", err))
	}

	if err := m.inspector.Close(); err != nil {
		errs = append(errs, fmt.Errorf("failed to close inspector: %w", err))
	}

	if len(errs) > 0 {
		return fmt.Errorf("errors closing Asynq components: %v", errs)
	}

	logx.Info("Asynq task manager closed successfully")
	return nil
}
