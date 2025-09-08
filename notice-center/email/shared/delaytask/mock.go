package delaytask

import (
	"context"
	"fmt"
	"sync"
	"time"

	"email-service/shared/errors"
)

// MockDelayTaskService Mock延时任务服务，用于测试
type MockDelayTaskService struct {
	mu    sync.RWMutex
	tasks map[string]*MockTask
}

// MockTask Mock任务
type MockTask struct {
	ID           string
	Status       string
	ScheduleTime time.Time
	ExecuteTime  time.Time
	Data         map[string]interface{}
	CallbackURL  string
	MaxRetries   int
	RetryCount   int
	RetryDelay   time.Duration
}

// NewMockDelayTaskService 创建Mock延时任务服务
func NewMockDelayTaskService() *MockDelayTaskService {
	return &MockDelayTaskService{
		tasks: make(map[string]*MockTask),
	}
}

// CreateTask 创建延时任务
func (m *MockDelayTaskService) CreateTask(ctx context.Context, req *CreateTaskRequest) (*CreateTaskResponse, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	// 检查任务是否已存在
	if _, exists := m.tasks[req.TaskID]; exists {
		return nil, errors.NewBusinessError(errors.CodeConflict, "task already exists")
	}
	
	scheduleTime := time.Now().Add(req.DelayTime)
	
	task := &MockTask{
		ID:           req.TaskID,
		Status:       "pending",
		ScheduleTime: scheduleTime,
		Data:         req.Data,
		CallbackURL:  req.CallbackURL,
		MaxRetries:   req.MaxRetries,
		RetryDelay:   req.RetryDelay,
	}
	
	m.tasks[req.TaskID] = task
	
	// 启动定时器模拟延时执行
	go m.scheduleTask(task)
	
	return &CreateTaskResponse{
		Success:      true,
		TaskID:       req.TaskID,
		Message:      "task created successfully",
		ScheduleTime: scheduleTime,
	}, nil
}

// CancelTask 取消延时任务
func (m *MockDelayTaskService) CancelTask(ctx context.Context, taskID string) (*CancelTaskResponse, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	task, exists := m.tasks[taskID]
	if !exists {
		return nil, errors.NewBusinessError(errors.CodeNotFound, "task not found")
	}
	
	if task.Status == "completed" || task.Status == "cancelled" {
		return &CancelTaskResponse{
			Success: false,
			Message: fmt.Sprintf("task is already %s", task.Status),
		}, nil
	}
	
	task.Status = "cancelled"
	
	return &CancelTaskResponse{
		Success: true,
		Message: "task cancelled successfully",
	}, nil
}

// QueryTask 查询延时任务状态
func (m *MockDelayTaskService) QueryTask(ctx context.Context, taskID string) (*QueryTaskResponse, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	task, exists := m.tasks[taskID]
	if !exists {
		return nil, errors.NewBusinessError(errors.CodeNotFound, "task not found")
	}
	
	resp := &QueryTaskResponse{
		Success:      true,
		TaskID:       task.ID,
		Status:       task.Status,
		ScheduleTime: task.ScheduleTime,
		Data:         task.Data,
	}
	
	if !task.ExecuteTime.IsZero() {
		resp.ExecuteTime = task.ExecuteTime
	}
	
	return resp, nil
}

// HealthCheck 健康检查
func (m *MockDelayTaskService) HealthCheck(ctx context.Context) error {
	return nil
}

// scheduleTask 调度任务执行
func (m *MockDelayTaskService) scheduleTask(task *MockTask) {
	// 等待到调度时间
	time.Sleep(time.Until(task.ScheduleTime))
	
	m.mu.Lock()
	defer m.mu.Unlock()
	
	// 检查任务是否已被取消
	if task.Status == "cancelled" {
		return
	}
	
	// 更新任务状态
	task.Status = "executing"
	task.ExecuteTime = time.Now()
	
	// 模拟执行回调
	go m.executeCallback(task)
}

// executeCallback 执行回调
func (m *MockDelayTaskService) executeCallback(task *MockTask) {
	// 模拟回调执行时间
	time.Sleep(100 * time.Millisecond)
	
	m.mu.Lock()
	defer m.mu.Unlock()
	
	// 更新任务状态为完成
	task.Status = "completed"
	
	// 在实际实现中，这里会发送HTTP回调请求
	// 这里只是简单地标记为完成
}

// GetAllTasks 获取所有任务（仅用于测试）
func (m *MockDelayTaskService) GetAllTasks() map[string]*MockTask {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	result := make(map[string]*MockTask)
	for k, v := range m.tasks {
		result[k] = v
	}
	return result
}

// ClearTasks 清空所有任务（仅用于测试）
func (m *MockDelayTaskService) ClearTasks() {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	m.tasks = make(map[string]*MockTask)
}

// SetTaskStatus 设置任务状态（仅用于测试）
func (m *MockDelayTaskService) SetTaskStatus(taskID, status string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	task, exists := m.tasks[taskID]
	if !exists {
		return errors.NewBusinessError(errors.CodeNotFound, "task not found")
	}
	
	task.Status = status
	if status == "executing" && task.ExecuteTime.IsZero() {
		task.ExecuteTime = time.Now()
	}
	
	return nil
}
