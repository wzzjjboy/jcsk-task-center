package delaytask

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"email-service/shared/config"
	"email-service/shared/errors"
)

// DelayTaskClient 延时任务服务客户端
type DelayTaskClient struct {
	baseURL    string
	timeout    time.Duration
	apiKey     string
	httpClient *http.Client
}

// NewDelayTaskClient 创建延时任务客户端
func NewDelayTaskClient(cfg config.DelayTaskConfig) *DelayTaskClient {
	return &DelayTaskClient{
		baseURL: cfg.BaseURL,
		timeout: time.Duration(cfg.Timeout) * time.Second,
		apiKey:  cfg.APIKey,
		httpClient: &http.Client{
			Timeout: time.Duration(cfg.Timeout) * time.Second,
		},
	}
}

// CreateTaskRequest 创建延时任务请求
type CreateTaskRequest struct {
	TaskID      string                 `json:"task_id"`
	DelayTime   time.Duration          `json:"delay_time"`   // 延时时间
	CallbackURL string                 `json:"callback_url"` // 回调地址
	Data        map[string]interface{} `json:"data"`         // 任务数据
	MaxRetries  int                    `json:"max_retries,omitempty"`
	RetryDelay  time.Duration          `json:"retry_delay,omitempty"`
}

// CreateTaskResponse 创建延时任务响应
type CreateTaskResponse struct {
	Success   bool   `json:"success"`
	TaskID    string `json:"task_id"`
	Message   string `json:"message"`
	ScheduleTime time.Time `json:"schedule_time,omitempty"`
}

// CancelTaskRequest 取消延时任务请求
type CancelTaskRequest struct {
	TaskID string `json:"task_id"`
}

// CancelTaskResponse 取消延时任务响应
type CancelTaskResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// QueryTaskRequest 查询延时任务请求
type QueryTaskRequest struct {
	TaskID string `json:"task_id"`
}

// QueryTaskResponse 查询延时任务响应
type QueryTaskResponse struct {
	Success      bool                   `json:"success"`
	TaskID       string                 `json:"task_id"`
	Status       string                 `json:"status"` // pending/executing/completed/cancelled/failed
	ScheduleTime time.Time              `json:"schedule_time,omitempty"`
	ExecuteTime  time.Time              `json:"execute_time,omitempty"`
	Data         map[string]interface{} `json:"data,omitempty"`
	Message      string                 `json:"message,omitempty"`
}

// CreateTask 创建延时任务
func (c *DelayTaskClient) CreateTask(ctx context.Context, req *CreateTaskRequest) (*CreateTaskResponse, error) {
	url := fmt.Sprintf("%s/api/v1/task", c.baseURL)
	
	// 设置默认值
	if req.MaxRetries == 0 {
		req.MaxRetries = 3
	}
	if req.RetryDelay == 0 {
		req.RetryDelay = 5 * time.Minute
	}
	
	resp, err := c.doRequest(ctx, "POST", url, req)
	if err != nil {
		return nil, fmt.Errorf("failed to create delay task: %w", err)
	}
	
	var result CreateTaskResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}
	
	if !result.Success {
		return nil, errors.NewBusinessError(errors.CodeInternalError, result.Message)
	}
	
	return &result, nil
}

// CancelTask 取消延时任务
func (c *DelayTaskClient) CancelTask(ctx context.Context, taskID string) (*CancelTaskResponse, error) {
	url := fmt.Sprintf("%s/api/v1/task/%s/cancel", c.baseURL, taskID)
	
	req := &CancelTaskRequest{TaskID: taskID}
	resp, err := c.doRequest(ctx, "POST", url, req)
	if err != nil {
		return nil, fmt.Errorf("failed to cancel delay task: %w", err)
	}
	
	var result CancelTaskResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}
	
	return &result, nil
}

// QueryTask 查询延时任务状态
func (c *DelayTaskClient) QueryTask(ctx context.Context, taskID string) (*QueryTaskResponse, error) {
	url := fmt.Sprintf("%s/api/v1/task/%s", c.baseURL, taskID)
	
	resp, err := c.doRequest(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to query delay task: %w", err)
	}
	
	var result QueryTaskResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}
	
	return &result, nil
}

// doRequest 执行HTTP请求
func (c *DelayTaskClient) doRequest(ctx context.Context, method, url string, body interface{}) ([]byte, error) {
	var reqBody io.Reader
	
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}
	
	req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	
	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	
	// 执行请求
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()
	
	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}
	
	// 检查HTTP状态码
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP error %d: %s", resp.StatusCode, string(respBody))
	}
	
	return respBody, nil
}

// HealthCheck 健康检查
func (c *DelayTaskClient) HealthCheck(ctx context.Context) error {
	url := fmt.Sprintf("%s/health", c.baseURL)
	
	_, err := c.doRequest(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("delay task service health check failed: %w", err)
	}
	
	return nil
}
