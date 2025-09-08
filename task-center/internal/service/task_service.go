package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"task-center/internal/asynq"
	"task-center/internal/model"
	"task-center/internal/repository"

	"github.com/zeromicro/go-zero/core/logx"
)

// TaskService 任务服务接口
type TaskService interface {
	CreateTask(ctx context.Context, req *CreateTaskRequest) (*model.Task, error)
	GetTask(ctx context.Context, id string) (*model.Task, error)
	ListTasks(ctx context.Context, req *ListTasksRequest) (*ListTasksResponse, error)
	CancelTask(ctx context.Context, id string) error
	UpdateTask(ctx context.Context, id string, req *UpdateTaskRequest) (*model.Task, error)
	GetTaskStats(ctx context.Context) (*model.TaskStats, error)
	GetTaskStatsByTimeRange(ctx context.Context, start, end time.Time) (*model.TaskStats, error)
	GetExecutionLogs(ctx context.Context, taskID string, limit, offset int) ([]*model.ExecutionLog, error)
}

// CreateTaskRequest 创建任务请求
type CreateTaskRequest struct {
	CallbackURL    string            `json:"callback_url" validate:"required,url"`
	HTTPMethod     string            `json:"http_method" validate:"required,oneof=GET POST PUT DELETE PATCH"`
	RequestHeaders map[string]string `json:"request_headers,omitempty"`
	Payload        []byte            `json:"payload,omitempty"`
	RetryIntervals []string          `json:"retry_intervals,omitempty"`
	MaxRetries     int               `json:"max_retries" validate:"min=0,max=10"`
	ExecuteAt      *time.Time        `json:"execute_at,omitempty"`
	Timeout        int               `json:"timeout" validate:"min=1000,max=300000"` // 毫秒
	Description    string            `json:"description,omitempty"`
	BusinessID     string            `json:"business_id,omitempty"`
	Priority       int               `json:"priority" validate:"min=1,max=10"`
}

// UpdateTaskRequest 更新任务请求
type UpdateTaskRequest struct {
	CallbackURL    *string           `json:"callback_url,omitempty"`
	HTTPMethod     *string           `json:"http_method,omitempty"`
	RequestHeaders map[string]string `json:"request_headers,omitempty"`
	Payload        *[]byte           `json:"payload,omitempty"`
	RetryIntervals []string          `json:"retry_intervals,omitempty"`
	MaxRetries     *int              `json:"max_retries,omitempty"`
	ExecuteAt      *time.Time        `json:"execute_at,omitempty"`
	Timeout        *int              `json:"timeout,omitempty"`
	Description    *string           `json:"description,omitempty"`
	BusinessID     *string           `json:"business_id,omitempty"`
	Priority       *int              `json:"priority,omitempty"`
}

// ListTasksRequest 列表查询请求
type ListTasksRequest struct {
	Status     *model.TaskStatus `json:"status,omitempty"`
	BusinessID *string           `json:"business_id,omitempty"`
	StartTime  *time.Time        `json:"start_time,omitempty"`
	EndTime    *time.Time        `json:"end_time,omitempty"`
	Page       int               `json:"page" validate:"min=1"`
	Size       int               `json:"size" validate:"min=1,max=100"`
}

// ListTasksResponse 列表查询响应
type ListTasksResponse struct {
	Tasks []*model.Task `json:"tasks"`
	Total int64         `json:"total"`
	Page  int           `json:"page"`
	Size  int           `json:"size"`
}

// taskServiceImpl 任务服务实现
type taskServiceImpl struct {
	taskRepo repository.TaskRepository
	logRepo  repository.ExecutionLogRepository
	asynqMgr asynq.AsynqTaskManager
}

// NewTaskService 创建任务服务
func NewTaskService(
	taskRepo repository.TaskRepository,
	logRepo repository.ExecutionLogRepository,
	asynqMgr asynq.AsynqTaskManager,
) TaskService {
	return &taskServiceImpl{
		taskRepo: taskRepo,
		logRepo:  logRepo,
		asynqMgr: asynqMgr,
	}
}

// CreateTask 创建任务
func (s *taskServiceImpl) CreateTask(ctx context.Context, req *CreateTaskRequest) (*model.Task, error) {
	// 验证请求参数
	if err := s.validateCreateRequest(req); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// 创建任务模型
	task := &model.Task{
		ID:             generateTaskID(),
		CallbackURL:    req.CallbackURL,
		HTTPMethod:     req.HTTPMethod,
		RequestHeaders: convertHeaders(req.RequestHeaders),
		Payload:        model.NullableJSON{RawMessage: json.RawMessage(req.Payload), Valid: len(req.Payload) > 0},
		MaxRetries:     req.MaxRetries,
		CurrentRetry:   0,
		Status:         model.TaskStatusPending,
		ExecuteAt:      req.ExecuteAt,
		Timeout:        int64(req.Timeout),
		Description:    req.Description,
		BusinessID:     req.BusinessID,
		Priority:       int8(req.Priority),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// 设置重试间隔
	if len(req.RetryIntervals) > 0 {
		if err := task.RetryIntervals.FromStringSlice(req.RetryIntervals); err != nil {
			return nil, fmt.Errorf("invalid retry intervals: %w", err)
		}
	} else {
		// 使用默认重试间隔
		task.RetryIntervals = model.DurationSlice{
			30 * time.Second,
			2 * time.Minute,
			5 * time.Minute,
		}
	}

	// 设置下次执行时间
	if task.ExecuteAt != nil {
		task.NextExecuteAt = task.ExecuteAt
	} else {
		now := time.Now()
		task.NextExecuteAt = &now
	}

	// 验证任务模型
	if err := task.Validate(); err != nil {
		return nil, fmt.Errorf("task validation failed: %w", err)
	}

	// 保存到数据库
	if err := s.taskRepo.Create(ctx, task); err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}

	// 提交到Asynq队列
	if _, err := s.asynqMgr.EnqueueTask(ctx, task); err != nil {
		// 如果队列提交失败，更新任务状态为失败
		if updateErr := s.taskRepo.UpdateStatus(ctx, task.ID, model.TaskStatusFailed); updateErr != nil {
			logx.Errorf("Failed to update task status after enqueue failure: %v", updateErr)
		}
		return nil, fmt.Errorf("failed to enqueue task: %w", err)
	}

	// 更新Asynq任务ID
	task.AsynqTaskID = task.ID // 使用任务ID作为Asynq任务ID
	if err := s.taskRepo.Update(ctx, task); err != nil {
		logx.Errorf("Failed to update task with Asynq ID: %v", err)
	}

	logx.Infof("Task created successfully: %s", task.ID)
	return task, nil
}

// GetTask 获取任务
func (s *taskServiceImpl) GetTask(ctx context.Context, id string) (*model.Task, error) {
	if id == "" {
		return nil, fmt.Errorf("task ID is required")
	}

	task, err := s.taskRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	return task, nil
}

// ListTasks 列表查询任务
func (s *taskServiceImpl) ListTasks(ctx context.Context, req *ListTasksRequest) (*ListTasksResponse, error) {
	// 验证分页参数
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Size <= 0 || req.Size > 100 {
		req.Size = 20
	}

	// 构建过滤条件
	filter := &repository.TaskFilter{
		Status:     req.Status,
		BusinessID: req.BusinessID,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
		Page:       req.Page,
		Size:       req.Size,
	}

	// 查询任务列表
	tasks, total, err := s.taskRepo.ListWithFilter(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to list tasks: %w", err)
	}

	return &ListTasksResponse{
		Tasks: tasks,
		Total: total,
		Page:  req.Page,
		Size:  req.Size,
	}, nil
}

// CancelTask 取消任务
func (s *taskServiceImpl) CancelTask(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("task ID is required")
	}

	// 获取任务信息
	task, err := s.taskRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get task: %w", err)
	}

	// 检查任务状态
	if !task.Status.CanTransitionTo(model.TaskStatusCancelled) {
		return fmt.Errorf("task cannot be cancelled in current status: %s", task.Status)
	}

	// 从Asynq队列中取消任务
	if err := s.asynqMgr.CancelTask(ctx, task.AsynqTaskID); err != nil {
		logx.Errorf("Failed to cancel task in Asynq: %v", err)
		// 继续执行，因为任务可能已经完成或不在队列中
	}

	// 更新任务状态
	if err := s.taskRepo.UpdateStatus(ctx, id, model.TaskStatusCancelled); err != nil {
		return fmt.Errorf("failed to update task status: %w", err)
	}

	logx.Infof("Task cancelled successfully: %s", id)
	return nil
}

// UpdateTask 更新任务
func (s *taskServiceImpl) UpdateTask(ctx context.Context, id string, req *UpdateTaskRequest) (*model.Task, error) {
	if id == "" {
		return nil, fmt.Errorf("task ID is required")
	}

	// 获取现有任务
	task, err := s.taskRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	// 检查任务是否可以更新
	if task.Status != model.TaskStatusPending {
		return nil, fmt.Errorf("only pending tasks can be updated")
	}

	// 更新字段
	updated := false
	if req.CallbackURL != nil && *req.CallbackURL != task.CallbackURL {
		task.CallbackURL = *req.CallbackURL
		updated = true
	}
	if req.HTTPMethod != nil && *req.HTTPMethod != task.HTTPMethod {
		task.HTTPMethod = *req.HTTPMethod
		updated = true
	}
	if req.RequestHeaders != nil {
		task.RequestHeaders = convertHeaders(req.RequestHeaders)
		updated = true
	}
	if req.Payload != nil {
		task.Payload = model.NullableJSON{RawMessage: json.RawMessage(*req.Payload), Valid: len(*req.Payload) > 0}
		updated = true
	}
	if req.RetryIntervals != nil {
		if err := task.RetryIntervals.FromStringSlice(req.RetryIntervals); err != nil {
			return nil, fmt.Errorf("invalid retry intervals: %w", err)
		}
		updated = true
	}
	if req.MaxRetries != nil && *req.MaxRetries != task.MaxRetries {
		task.MaxRetries = *req.MaxRetries
		updated = true
	}
	if req.ExecuteAt != nil {
		task.ExecuteAt = req.ExecuteAt
		task.NextExecuteAt = req.ExecuteAt
		updated = true
	}
	if req.Timeout != nil && int64(*req.Timeout) != task.Timeout {
		task.Timeout = int64(*req.Timeout)
		updated = true
	}
	if req.Description != nil && *req.Description != task.Description {
		task.Description = *req.Description
		updated = true
	}
	if req.BusinessID != nil && *req.BusinessID != task.BusinessID {
		task.BusinessID = *req.BusinessID
		updated = true
	}
	if req.Priority != nil && int8(*req.Priority) != task.Priority {
		task.Priority = int8(*req.Priority)
		updated = true
	}

	if !updated {
		return task, nil // 没有更新
	}

	// 验证更新后的任务
	if err := task.Validate(); err != nil {
		return nil, fmt.Errorf("task validation failed: %w", err)
	}

	// 更新时间戳
	task.UpdatedAt = time.Now()

	// 保存到数据库
	if err := s.taskRepo.Update(ctx, task); err != nil {
		return nil, fmt.Errorf("failed to update task: %w", err)
	}

	logx.Infof("Task updated successfully: %s", id)
	return task, nil
}

// GetTaskStats 获取任务统计信息
func (s *taskServiceImpl) GetTaskStats(ctx context.Context) (*model.TaskStats, error) {
	stats, err := s.taskRepo.GetTaskStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get task stats: %w", err)
	}
	return stats, nil
}

// GetTaskStatsByTimeRange 根据时间范围获取任务统计信息
func (s *taskServiceImpl) GetTaskStatsByTimeRange(ctx context.Context, start, end time.Time) (*model.TaskStats, error) {
	if start.After(end) {
		return nil, fmt.Errorf("start time must be before end time")
	}

	stats, err := s.taskRepo.GetTaskStatsByTimeRange(ctx, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to get task stats by time range: %w", err)
	}
	return stats, nil
}

// GetExecutionLogs 获取任务执行日志
func (s *taskServiceImpl) GetExecutionLogs(ctx context.Context, taskID string, limit, offset int) ([]*model.ExecutionLog, error) {
	if taskID == "" {
		return nil, fmt.Errorf("task ID is required")
	}

	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	logs, err := s.logRepo.GetByTaskID(ctx, taskID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get execution logs: %w", err)
	}

	return logs, nil
}

// validateCreateRequest 验证创建任务请求
func (s *taskServiceImpl) validateCreateRequest(req *CreateTaskRequest) error {
	if req.CallbackURL == "" {
		return fmt.Errorf("callback_url is required")
	}

	if req.HTTPMethod == "" {
		return fmt.Errorf("http_method is required")
	}

	validMethods := map[string]bool{
		"GET": true, "POST": true, "PUT": true, "DELETE": true, "PATCH": true,
	}
	if !validMethods[req.HTTPMethod] {
		return fmt.Errorf("invalid http_method: %s", req.HTTPMethod)
	}

	if req.MaxRetries < 0 || req.MaxRetries > 10 {
		return fmt.Errorf("max_retries must be between 0 and 10")
	}

	if req.Timeout < 1000 || req.Timeout > 300000 {
		return fmt.Errorf("timeout must be between 1000 and 300000 milliseconds")
	}

	if req.Priority < 1 || req.Priority > 10 {
		return fmt.Errorf("priority must be between 1 and 10")
	}

	return nil
}

// convertHeaders 转换请求头格式
func convertHeaders(headers map[string]string) model.JSONMap {
	if headers == nil {
		return make(model.JSONMap)
	}

	result := make(model.JSONMap)
	for k, v := range headers {
		result[k] = v
	}
	return result
}

// generateTaskID 生成任务ID
func generateTaskID() string {
	return fmt.Sprintf("task_%d", time.Now().UnixNano())
}
