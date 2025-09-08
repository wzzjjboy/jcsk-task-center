package scheduler

import (
	"context"
	"fmt"
	"time"

	"task-center/internal/asynq"
	"task-center/internal/model"
	"task-center/internal/repository"

	asynqlib "github.com/hibiken/asynq"
	"github.com/zeromicro/go-zero/core/logx"
)

// RetryScheduler 重试调度器接口
type RetryScheduler interface {
	ScheduleRetry(ctx context.Context, task *model.Task, attempt int) error
	CalculateNextRetryTime(task *model.Task, attempt int) (*time.Time, error)
	ShouldRetry(task *model.Task, attempt int) bool
	GetRetryInterval(task *model.Task, attempt int) (time.Duration, error)
	ProcessFailedTasks(ctx context.Context) error
	ProcessPendingTasks(ctx context.Context) error
}

// retrySchedulerImpl 重试调度器实现
type retrySchedulerImpl struct {
	taskRepo repository.TaskRepository
	logRepo  repository.ExecutionLogRepository
	asynqMgr asynq.AsynqTaskManager
}

// NewRetryScheduler 创建重试调度器
func NewRetryScheduler(
	taskRepo repository.TaskRepository,
	logRepo repository.ExecutionLogRepository,
	asynqMgr asynq.AsynqTaskManager,
) RetryScheduler {
	return &retrySchedulerImpl{
		taskRepo: taskRepo,
		logRepo:  logRepo,
		asynqMgr: asynqMgr,
	}
}

// ScheduleRetry 调度重试任务
func (s *retrySchedulerImpl) ScheduleRetry(ctx context.Context, task *model.Task, attempt int) error {
	// 检查是否应该重试
	if !s.ShouldRetry(task, attempt) {
		logx.Infof("Task %s has reached max retries, marking as failed", task.ID)
		return s.taskRepo.UpdateStatus(ctx, task.ID, model.TaskStatusFailed)
	}

	// 计算下次重试时间
	nextRetryTime, err := s.CalculateNextRetryTime(task, attempt)
	if err != nil {
		return fmt.Errorf("failed to calculate next retry time: %w", err)
	}

	// 更新任务信息
	task.CurrentRetry = attempt
	task.NextExecuteAt = nextRetryTime
	task.Status = model.TaskStatusPending
	task.UpdatedAt = time.Now()

	// 保存任务更新
	if err := s.taskRepo.Update(ctx, task); err != nil {
		return fmt.Errorf("failed to update task for retry: %w", err)
	}

	// 重新提交到队列
	opts := []asynqlib.Option{
		asynqlib.ProcessAt(*nextRetryTime),
		asynqlib.MaxRetry(task.MaxRetries - attempt), // 剩余重试次数
	}

	if _, err := s.asynqMgr.EnqueueTask(ctx, task, opts...); err != nil {
		return fmt.Errorf("failed to enqueue retry task: %w", err)
	}

	logx.Infof("Task %s scheduled for retry %d at %v", task.ID, attempt, nextRetryTime)
	return nil
}

// CalculateNextRetryTime 计算下次重试时间
func (s *retrySchedulerImpl) CalculateNextRetryTime(task *model.Task, attempt int) (*time.Time, error) {
	interval, err := s.GetRetryInterval(task, attempt)
	if err != nil {
		return nil, err
	}

	nextTime := time.Now().Add(interval)
	return &nextTime, nil
}

// ShouldRetry 判断是否应该重试
func (s *retrySchedulerImpl) ShouldRetry(task *model.Task, attempt int) bool {
	// 检查重试次数限制
	if attempt >= task.MaxRetries {
		return false
	}

	// 检查任务状态
	if task.Status == model.TaskStatusCancelled || task.Status == model.TaskStatusCompleted {
		return false
	}

	return true
}

// GetRetryInterval 获取重试间隔
func (s *retrySchedulerImpl) GetRetryInterval(task *model.Task, attempt int) (time.Duration, error) {
	// 如果有自定义重试间隔配置
	if len(task.RetryIntervals) > 0 {
		if attempt < len(task.RetryIntervals) {
			return task.RetryIntervals[attempt], nil
		}
		// 如果超出配置的重试间隔数量，使用最后一个间隔
		return task.RetryIntervals[len(task.RetryIntervals)-1], nil
	}

	// 使用默认的指数退避策略
	return s.calculateExponentialBackoff(attempt), nil
}

// calculateExponentialBackoff 计算指数退避间隔
func (s *retrySchedulerImpl) calculateExponentialBackoff(attempt int) time.Duration {
	// 基础间隔：30秒
	baseInterval := 30 * time.Second

	// 指数退避：2^attempt * baseInterval
	// 但设置最大间隔为30分钟
	maxInterval := 30 * time.Minute

	interval := time.Duration(1<<uint(attempt)) * baseInterval
	if interval > maxInterval {
		interval = maxInterval
	}

	return interval
}

// ProcessFailedTasks 处理失败的任务
func (s *retrySchedulerImpl) ProcessFailedTasks(ctx context.Context) error {
	// 获取失败状态的任务
	failedTasks, err := s.taskRepo.ListByStatus(ctx, model.TaskStatusFailed, 100)
	if err != nil {
		return fmt.Errorf("failed to get failed tasks: %w", err)
	}

	processedCount := 0
	for _, task := range failedTasks {
		// 检查是否可以重试
		if s.ShouldRetry(task, task.CurrentRetry+1) {
			if err := s.ScheduleRetry(ctx, task, task.CurrentRetry+1); err != nil {
				logx.Errorf("Failed to schedule retry for task %s: %v", task.ID, err)
				continue
			}
			processedCount++
		}
	}

	if processedCount > 0 {
		logx.Infof("Processed %d failed tasks for retry", processedCount)
	}

	return nil
}

// ProcessPendingTasks 处理待执行的任务
func (s *retrySchedulerImpl) ProcessPendingTasks(ctx context.Context) error {
	// 获取应该执行的待处理任务
	pendingTasks, err := s.taskRepo.ListPendingTasks(ctx)
	if err != nil {
		return fmt.Errorf("failed to get pending tasks: %w", err)
	}

	now := time.Now()
	processedCount := 0

	for _, task := range pendingTasks {
		// 检查是否到了执行时间
		if task.NextExecuteAt != nil && task.NextExecuteAt.After(now) {
			continue // 还没到执行时间
		}

		// 检查任务是否已经在队列中
		if task.AsynqTaskID != "" {
			taskInfo, err := s.asynqMgr.GetTaskInfo(ctx, task.AsynqTaskID)
			if err == nil && taskInfo != nil {
				continue // 任务已经在队列中
			}
		}

		// 重新提交到队列
		if _, err := s.asynqMgr.EnqueueTask(ctx, task); err != nil {
			logx.Errorf("Failed to enqueue pending task %s: %v", task.ID, err)
			continue
		}

		processedCount++
	}

	if processedCount > 0 {
		logx.Infof("Processed %d pending tasks", processedCount)
	}

	return nil
}

// TaskStatusManager 任务状态管理器
type TaskStatusManager struct {
	taskRepo repository.TaskRepository
}

// NewTaskStatusManager 创建任务状态管理器
func NewTaskStatusManager(taskRepo repository.TaskRepository) *TaskStatusManager {
	return &TaskStatusManager{
		taskRepo: taskRepo,
	}
}

// TransitionTaskStatus 转换任务状态
func (m *TaskStatusManager) TransitionTaskStatus(ctx context.Context, taskID string, newStatus model.TaskStatus) error {
	// 获取当前任务
	task, err := m.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return fmt.Errorf("failed to get task: %w", err)
	}

	// 验证状态转换是否合法
	if !task.Status.CanTransitionTo(newStatus) {
		return fmt.Errorf("invalid status transition from %s to %s", task.Status, newStatus)
	}

	// 更新状态
	if err := m.taskRepo.UpdateStatus(ctx, taskID, newStatus); err != nil {
		return fmt.Errorf("failed to update task status: %w", err)
	}

	logx.Infof("Task %s status changed from %s to %s", taskID, task.Status, newStatus)
	return nil
}

// ValidateStatusTransition 验证状态转换
func (m *TaskStatusManager) ValidateStatusTransition(currentStatus, newStatus model.TaskStatus) error {
	// 定义合法的状态转换
	validTransitions := map[model.TaskStatus][]model.TaskStatus{
		model.TaskStatusPending: {
			model.TaskStatusRunning,
			model.TaskStatusCancelled,
		},
		model.TaskStatusRunning: {
			model.TaskStatusCompleted,
			model.TaskStatusFailed,
			model.TaskStatusCancelled,
		},
		model.TaskStatusFailed: {
			model.TaskStatusPending, // 重试
			model.TaskStatusCancelled,
		},
		model.TaskStatusCompleted: {
			// 完成状态不能转换到其他状态
		},
		model.TaskStatusCancelled: {
			// 取消状态不能转换到其他状态
		},
	}

	allowedStatuses, exists := validTransitions[currentStatus]
	if !exists {
		return fmt.Errorf("unknown current status: %s", currentStatus)
	}

	for _, allowed := range allowedStatuses {
		if allowed == newStatus {
			return nil
		}
	}

	return fmt.Errorf("invalid transition from %s to %s", currentStatus, newStatus)
}

// GetTasksByStatusAndTimeRange 根据状态和时间范围获取任务
func (m *TaskStatusManager) GetTasksByStatusAndTimeRange(
	ctx context.Context,
	status model.TaskStatus,
	start, end time.Time,
	limit int,
) ([]*model.Task, error) {
	filter := &repository.TaskFilter{
		Status:    &status,
		StartTime: &start,
		EndTime:   &end,
		Page:      1,
		Size:      limit,
	}

	tasks, _, err := m.taskRepo.ListWithFilter(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get tasks by status and time range: %w", err)
	}

	return tasks, nil
}
