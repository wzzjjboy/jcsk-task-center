package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"task-center/internal/model"
)

// APIClient API客户端
type APIClient struct {
	baseURL    string
	httpClient *http.Client
}

// CreateTaskRequest 创建任务请求
type CreateTaskRequest struct {
	CallbackURL    string   `json:"callback_url"`
	Payload        string   `json:"payload,omitempty"`
	RetryIntervals []string `json:"retry_intervals,omitempty"`
	Timeout        string   `json:"timeout,omitempty"`
	ExecuteAt      string   `json:"execute_at,omitempty"`
	Description    string   `json:"description,omitempty"`
}

// TaskResponse 任务响应
type TaskResponse struct {
	ID             string            `json:"id"`
	BusinessID     string            `json:"business_id"`
	CallbackURL    string            `json:"callback_url"`
	HTTPMethod     string            `json:"http_method"`
	RequestHeaders map[string]string `json:"request_headers"`
	Payload        json.RawMessage   `json:"payload"`
	Status         model.TaskStatus  `json:"status"`
	MaxRetries     int               `json:"max_retries"`
	RetryCount     int               `json:"retry_count"`
	Priority       int               `json:"priority"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
	ScheduledAt    *time.Time        `json:"scheduled_at"`
	CompletedAt    *time.Time        `json:"completed_at"`
	LastError      string            `json:"last_error"`
}

// TaskListResponse 任务列表响应
type TaskListResponse struct {
	Tasks []TaskResponse `json:"tasks"`
	Total int            `json:"total"`
	Page  int            `json:"page"`
	Size  int            `json:"size"`
}

// APIResponse 通用API响应
type APIResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// NewAPIClient 创建新的API客户端
func NewAPIClient(baseURL string) *APIClient {
	return &APIClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// CreateTask 创建任务
func (c *APIClient) CreateTask(req *CreateTaskRequest) (*TaskResponse, error) {
	url := fmt.Sprintf("%s/api/v1/tasks", c.baseURL)

	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("API error: status=%d, body=%s", resp.StatusCode, string(body))
	}

	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	// 将data部分转换为TaskResponse
	dataBytes, err := json.Marshal(apiResp.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal data: %w", err)
	}

	var task TaskResponse
	if err := json.Unmarshal(dataBytes, &task); err != nil {
		return nil, fmt.Errorf("failed to unmarshal task: %w", err)
	}

	return &task, nil
}

// GetTask 获取任务详情
func (c *APIClient) GetTask(taskID string) (*TaskResponse, error) {
	url := fmt.Sprintf("%s/api/v1/tasks/%s", c.baseURL, taskID)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("task not found: %s", taskID)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error: status=%d, body=%s", resp.StatusCode, string(body))
	}

	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	dataBytes, err := json.Marshal(apiResp.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal data: %w", err)
	}

	var task TaskResponse
	if err := json.Unmarshal(dataBytes, &task); err != nil {
		return nil, fmt.Errorf("failed to unmarshal task: %w", err)
	}

	return &task, nil
}

// ListTasks 获取任务列表
func (c *APIClient) ListTasks(businessID string, status model.TaskStatus, page, size int) (*TaskListResponse, error) {
	url := fmt.Sprintf("%s/api/v1/tasks?page=%d&size=%d", c.baseURL, page, size)

	if businessID != "" {
		url += fmt.Sprintf("&business_id=%s", businessID)
	}

	if status != "" {
		url += fmt.Sprintf("&status=%s", status)
	}

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error: status=%d, body=%s", resp.StatusCode, string(body))
	}

	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	dataBytes, err := json.Marshal(apiResp.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal data: %w", err)
	}

	var taskList TaskListResponse
	if err := json.Unmarshal(dataBytes, &taskList); err != nil {
		return nil, fmt.Errorf("failed to unmarshal task list: %w", err)
	}

	return &taskList, nil
}

// CancelTask 取消任务
func (c *APIClient) CancelTask(taskID string) error {
	url := fmt.Sprintf("%s/api/v1/tasks/%s/cancel", c.baseURL, taskID)

	req, err := http.NewRequest("POST", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("task not found: %s", taskID)
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error: status=%d, body=%s", resp.StatusCode, string(body))
	}

	return nil
}

// DeleteTask 删除任务
func (c *APIClient) DeleteTask(taskID string) error {
	url := fmt.Sprintf("%s/api/v1/tasks/%s", c.baseURL, taskID)

	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("task not found: %s", taskID)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error: status=%d, body=%s", resp.StatusCode, string(body))
	}

	return nil
}

// HealthCheck 健康检查
func (c *APIClient) HealthCheck() error {
	url := fmt.Sprintf("%s/api/v1/health", c.baseURL)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("health check failed: status=%d, body=%s", resp.StatusCode, string(body))
	}

	return nil
}

// GetMetrics 获取指标
func (c *APIClient) GetMetrics() (string, error) {
	url := fmt.Sprintf("%s/metrics", c.baseURL)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("metrics error: status=%d, body=%s", resp.StatusCode, string(body))
	}

	return string(body), nil
}
