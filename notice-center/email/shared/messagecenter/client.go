package messagecenter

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
	"email-service/shared/utils"
)

// MessageCenterClient 消息中心客户端
type MessageCenterClient struct {
	config     config.MessageCenterConfig
	httpClient *http.Client
}

// NewMessageCenterClient 创建消息中心客户端
func NewMessageCenterClient(cfg config.MessageCenterConfig) *MessageCenterClient {
	return &MessageCenterClient{
		config: cfg,
		httpClient: &http.Client{
			Timeout: time.Duration(cfg.Timeout) * time.Second,
		},
	}
}

// PublishMessageRequest 发布消息请求（按照消息中心API协议）
type PublishMessageRequest struct {
	TopicName string            `json:"topic_name"`
	Content   string            `json:"content"`
	Headers   map[string]string `json:"headers,omitempty"`
	TraceId   string            `json:"trace_id,omitempty"`
}

// PublishMessageResponse 发布消息响应（按照消息中心API协议）
type PublishMessageResponse struct {
	MessageId string `json:"message_id"`
	Status    string `json:"status"`
	Message   string `json:"message"`
}

// HealthResponse 健康检查响应（按照消息中心API协议）
type HealthResponse struct {
	Status    string            `json:"status"`
	Timestamp string            `json:"timestamp"`
	Services  map[string]string `json:"services"`
}

// PublishMessage 发布消息到消息中心（按照API协议）
func (c *MessageCenterClient) PublishMessage(ctx context.Context, req *PublishMessageRequest) (*PublishMessageResponse, error) {
	// 设置默认主题
	if req.TopicName == "" {
		req.TopicName = c.config.Topic
	}

	// 序列化请求
	requestBody, err := json.Marshal(req)
	if err != nil {
		return nil, errors.NewBusinessError(errors.ErrInvalidParams.Code, fmt.Sprintf("序列化请求失败: %v", err))
	}

	// 创建HTTP请求（按照API协议使用 /api/v1/messages）
	url := fmt.Sprintf("%s/api/v1/messages", c.config.BaseURL)
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, errors.NewBusinessError(errors.ErrInternalError.Code, fmt.Sprintf("创建HTTP请求失败: %v", err))
	}

	// 设置请求头
	httpReq.Header.Set("Content-Type", "application/json")
	if c.config.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	}

	// 发送请求
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, errors.NewBusinessError(errors.ErrInternalError.Code, fmt.Sprintf("消息中心请求失败: %v", err))
	}
	defer resp.Body.Close()

	// 读取响应
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.NewBusinessError(errors.ErrInternalError.Code, fmt.Sprintf("读取响应失败: %v", err))
	}

	// 解析响应
	var response PublishMessageResponse
	if err := json.Unmarshal(responseBody, &response); err != nil {
		return nil, errors.NewBusinessError(errors.ErrInternalError.Code, fmt.Sprintf("解析响应失败: %v", err))
	}

	// 检查响应状态
	if resp.StatusCode != http.StatusOK {
		return &response, errors.NewBusinessError(errors.ErrInternalError.Code, fmt.Sprintf("消息中心返回错误: %s", response.Message))
	}

	return &response, nil
}

// SendEmailTask 发送邮件任务（按照API协议）
func (c *MessageCenterClient) SendEmailTask(ctx context.Context, emailData map[string]interface{}, scheduleAt *time.Time, priority int) (string, error) {
	// 将邮件数据序列化为JSON字符串作为消息内容
	contentBytes, err := json.Marshal(emailData)
	if err != nil {
		return "", errors.NewBusinessError(errors.ErrInvalidParams.Code, fmt.Sprintf("序列化邮件数据失败: %v", err))
	}

	// 生成TraceId
	traceId := utils.GenerateID("trace")

	// 构建发布消息请求
	req := &PublishMessageRequest{
		TopicName: c.config.Topic,
		Content:   string(contentBytes),
		Headers: map[string]string{
			"Content-Type": "application/json",
			"Priority":     fmt.Sprintf("%d", priority),
		},
		TraceId: traceId,
	}

	// 如果有延时时间，添加到Headers中
	if scheduleAt != nil {
		req.Headers["Schedule-At"] = scheduleAt.Format(time.RFC3339)
	}

	// 发布消息
	response, err := c.PublishMessage(ctx, req)
	if err != nil {
		return "", err
	}

	return response.MessageId, nil
}

// GetTaskStatus 获取任务状态
func (c *MessageCenterClient) GetTaskStatus(ctx context.Context, taskID string) (map[string]interface{}, error) {
	// 创建HTTP请求
	url := fmt.Sprintf("%s/api/v1/tasks/%s", c.config.BaseURL, taskID)
	httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, errors.NewBusinessError(errors.ErrInternalError.Code, fmt.Sprintf("创建HTTP请求失败: %v", err))
	}

	// 设置请求头
	if c.config.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	}

	// 发送请求
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, errors.NewBusinessError(errors.ErrInternalError.Code, fmt.Sprintf("消息中心请求失败: %v", err))
	}
	defer resp.Body.Close()

	// 读取响应
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.NewBusinessError(errors.ErrInternalError.Code, fmt.Sprintf("读取响应失败: %v", err))
	}

	// 解析响应
	var result map[string]interface{}
	if err := json.Unmarshal(responseBody, &result); err != nil {
		return nil, errors.NewBusinessError(errors.ErrInternalError.Code, fmt.Sprintf("解析响应失败: %v", err))
	}

	return result, nil
}

// HealthCheck 健康检查（按照API协议）
func (c *MessageCenterClient) HealthCheck(ctx context.Context) (*HealthResponse, error) {
	url := fmt.Sprintf("%s/api/v1/health", c.config.BaseURL)
	httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("消息中心健康检查失败，状态码: %d", resp.StatusCode)
	}

	// 读取响应
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取健康检查响应失败: %v", err)
	}

	// 解析响应
	var healthResp HealthResponse
	if err := json.Unmarshal(responseBody, &healthResp); err != nil {
		return nil, fmt.Errorf("解析健康检查响应失败: %v", err)
	}

	return &healthResp, nil
}
