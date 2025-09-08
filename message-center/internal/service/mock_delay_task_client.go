package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
)

// MockDelayTaskClient Mock延时任务客户端，用于测试和开发
type MockDelayTaskClient struct {
	tasks map[string]*MockTask
	mu    sync.RWMutex
}

// MockTask Mock任务
type MockTask struct {
	ID          string
	Status      string
	ScheduledAt time.Time
	CreatedAt   time.Time
	ExecutedAt  *time.Time
	CallbackURL string
	TaskData    map[string]string
	ErrorMsg    string
}

// NewMockDelayTaskClient 创建Mock延时任务客户端
func NewMockDelayTaskClient() DelayTaskClient {
	return &MockDelayTaskClient{
		tasks: make(map[string]*MockTask),
	}
}

// CreateTask 创建延时任务
func (c *MockDelayTaskClient) CreateTask(ctx context.Context, task *ExternalDelayTask) (*ExternalTaskResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// 生成外部任务ID
	externalTaskID := uuid.New().String()

	// 创建Mock任务
	mockTask := &MockTask{
		ID:          externalTaskID,
		Status:      "pending",
		ScheduledAt: task.ScheduledAt,
		CreatedAt:   time.Now(),
		CallbackURL: task.CallbackURL,
		TaskData:    task.TaskData,
	}

	c.tasks[externalTaskID] = mockTask

	logx.Infof("mock delay task created: id=%s, scheduled_at=%v", externalTaskID, task.ScheduledAt)

	// 模拟异步执行任务
	go c.simulateTaskExecution(externalTaskID, task.ScheduledAt, task.CallbackURL)

	return &ExternalTaskResponse{
		TaskID:    externalTaskID,
		Status:    "pending",
		CreatedAt: time.Now(),
	}, nil
}

// CancelTask 取消延时任务
func (c *MockDelayTaskClient) CancelTask(ctx context.Context, taskID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	task, exists := c.tasks[taskID]
	if !exists {
		return fmt.Errorf("task not found: %s", taskID)
	}

	if task.Status != "pending" {
		return fmt.Errorf("task cannot be cancelled, current status: %s", task.Status)
	}

	task.Status = "cancelled"
	logx.Infof("mock delay task cancelled: id=%s", taskID)

	return nil
}

// GetTaskStatus 获取任务状态
func (c *MockDelayTaskClient) GetTaskStatus(ctx context.Context, taskID string) (*ExternalTaskStatus, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	task, exists := c.tasks[taskID]
	if !exists {
		return nil, fmt.Errorf("task not found: %s", taskID)
	}

	status := &ExternalTaskStatus{
		TaskID:      task.ID,
		Status:      task.Status,
		ScheduledAt: task.ScheduledAt,
		ErrorMsg:    task.ErrorMsg,
	}

	if task.ExecutedAt != nil {
		status.ExecutedAt = task.ExecutedAt
	}

	return status, nil
}

// simulateTaskExecution 模拟任务执行
func (c *MockDelayTaskClient) simulateTaskExecution(taskID string, scheduledAt time.Time, callbackURL string) {
	// 等待到调度时间
	now := time.Now()
	if scheduledAt.After(now) {
		time.Sleep(scheduledAt.Sub(now))
	}

	c.mu.Lock()
	task, exists := c.tasks[taskID]
	if !exists || task.Status != "pending" {
		c.mu.Unlock()
		return
	}

	// 模拟执行
	executedAt := time.Now()
	task.Status = "executed"
	task.ExecutedAt = &executedAt
	c.mu.Unlock()

	logx.Infof("mock delay task executed: id=%s, executed_at=%v", taskID, executedAt)

	// 这里可以模拟回调，但在实际实现中应该由第三方系统调用回调接口
	// 在测试中，我们可以手动触发回调
}

// HTTPDelayTaskClient HTTP延时任务客户端，用于集成真实的第三方延时任务系统
type HTTPDelayTaskClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// NewHTTPDelayTaskClient 创建HTTP延时任务客户端
func NewHTTPDelayTaskClient(baseURL, apiKey string) DelayTaskClient {
	return &HTTPDelayTaskClient{
		baseURL: baseURL,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// CreateTask 创建延时任务
func (c *HTTPDelayTaskClient) CreateTask(ctx context.Context, task *ExternalDelayTask) (*ExternalTaskResponse, error) {
	// 构建请求体
	requestBody := map[string]interface{}{
		"id":           task.ID,
		"scheduled_at": task.ScheduledAt.Unix(),
		"callback_url": task.CallbackURL,
		"task_data":    task.TaskData,
	}

	if task.RetryPolicy != nil {
		requestBody["retry_policy"] = map[string]interface{}{
			"max_retries": task.RetryPolicy.MaxRetries,
			"interval":    task.RetryPolicy.Interval.Seconds(),
		}
	}

	// 序列化请求体
	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request body failed: %w", err)
	}

	// 创建HTTP请求
	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/tasks", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", c.apiKey)
	req.Header.Set("User-Agent", "message-center/1.0")

	// 发送HTTP请求
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body failed: %w", err)
	}

	// 检查状态码
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(body))
	}

	// 解析响应
	var taskResp ExternalTaskResponse
	if err := json.Unmarshal(body, &taskResp); err != nil {
		return nil, fmt.Errorf("unmarshal response failed: %w", err)
	}

	logx.Infof("delay task created: id=%s, external_id=%s, status=%s", task.ID, taskResp.TaskID, taskResp.Status)
	return &taskResp, nil
}

// CancelTask 取消延时任务
func (c *HTTPDelayTaskClient) CancelTask(ctx context.Context, taskID string) error {
	// 创建DELETE请求
	req, err := http.NewRequestWithContext(ctx, "DELETE", c.baseURL+"/tasks/"+taskID, nil)
	if err != nil {
		return fmt.Errorf("create cancel request failed: %w", err)
	}

	// 设置请求头
	req.Header.Set("X-API-Key", c.apiKey)
	req.Header.Set("User-Agent", "message-center/1.0")

	// 发送HTTP请求
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("cancel request failed: %w", err)
	}
	defer resp.Body.Close()

	// 检查状态码
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusNotFound {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(body))
	}

	logx.Infof("delay task cancelled: id=%s", taskID)
	return nil
}

// GetTaskStatus 获取任务状态
func (c *HTTPDelayTaskClient) GetTaskStatus(ctx context.Context, taskID string) (*ExternalTaskStatus, error) {
	// 创建GET请求
	req, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/tasks/"+taskID, nil)
	if err != nil {
		return nil, fmt.Errorf("create status request failed: %w", err)
	}

	// 设置请求头
	req.Header.Set("X-API-Key", c.apiKey)
	req.Header.Set("User-Agent", "message-center/1.0")

	// 发送HTTP请求
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("status request failed: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read status response failed: %w", err)
	}

	// 检查状态码
	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("task not found: %s", taskID)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(body))
	}

	// 解析响应
	var status ExternalTaskStatus
	if err := json.Unmarshal(body, &status); err != nil {
		return nil, fmt.Errorf("unmarshal status response failed: %w", err)
	}

	return &status, nil
}
