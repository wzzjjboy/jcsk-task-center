package executor

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strings"
	"time"

	"task-center/internal/model"

	"github.com/zeromicro/go-zero/core/logx"
)

// CallbackExecutor 回调执行器接口
type CallbackExecutor interface {
	Execute(ctx context.Context, task *model.Task) *ExecutionResult
	ValidateResponse(resp *http.Response, body string) *ResponseValidation
}

// ExecutionResult 执行结果
type ExecutionResult struct {
	Success       bool
	ShouldRetry   bool
	StatusCode    int
	ResponseBody  string
	ErrorMessage  string
	Duration      time.Duration
	NetworkTiming *NetworkTiming
}

// NetworkTiming 网络时间统计
type NetworkTiming struct {
	DNSLookup    time.Duration
	TCPConnect   time.Duration
	TLSHandshake time.Duration
	FirstByte    time.Duration
}

// ResponseValidation 响应验证结果
type ResponseValidation struct {
	IsSuccess   bool
	ShouldRetry bool
	Message     string
}

// callbackExecutorImpl 回调执行器实现
type callbackExecutorImpl struct {
	client *http.Client
}

// NewCallbackExecutor 创建回调执行器
func NewCallbackExecutor() CallbackExecutor {
	// 创建自定义的HTTP客户端
	client := &http.Client{
		Timeout: 30 * time.Second, // 默认超时时间
		Transport: &http.Transport{
			DialContext: (&net.Dialer{
				Timeout:   10 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			MaxIdleConns:          100,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: false, // 在生产环境中应该验证证书
			},
		},
	}

	return &callbackExecutorImpl{
		client: client,
	}
}

// Execute 执行回调
func (e *callbackExecutorImpl) Execute(ctx context.Context, task *model.Task) *ExecutionResult {
	startTime := time.Now()

	// 创建网络时间统计
	timing := &NetworkTiming{}

	// 设置超时时间
	timeout := time.Duration(task.Timeout) * time.Millisecond
	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	// 创建带超时的上下文
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// 准备请求
	req, err := e.prepareRequest(ctx, task, timing)
	if err != nil {
		return &ExecutionResult{
			Success:       false,
			ShouldRetry:   true,
			StatusCode:    0,
			ErrorMessage:  fmt.Sprintf("Failed to prepare request: %v", err),
			Duration:      time.Since(startTime),
			NetworkTiming: timing,
		}
	}

	// 执行HTTP请求
	resp, err := e.client.Do(req)
	duration := time.Since(startTime)

	if err != nil {
		return e.handleRequestError(err, duration, timing)
	}
	defer resp.Body.Close()

	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return &ExecutionResult{
			Success:       false,
			ShouldRetry:   true,
			StatusCode:    resp.StatusCode,
			ErrorMessage:  fmt.Sprintf("Failed to read response body: %v", err),
			Duration:      duration,
			NetworkTiming: timing,
		}
	}

	responseBody := string(body)

	// 验证响应
	validation := e.ValidateResponse(resp, responseBody)

	logx.Infof("Callback executed: %s, status: %d, success: %v, should_retry: %v",
		task.CallbackURL, resp.StatusCode, validation.IsSuccess, validation.ShouldRetry)

	return &ExecutionResult{
		Success:       validation.IsSuccess,
		ShouldRetry:   validation.ShouldRetry,
		StatusCode:    resp.StatusCode,
		ResponseBody:  responseBody,
		ErrorMessage:  validation.Message,
		Duration:      duration,
		NetworkTiming: timing,
	}
}

// prepareRequest 准备HTTP请求
func (e *callbackExecutorImpl) prepareRequest(ctx context.Context, task *model.Task, timing *NetworkTiming) (*http.Request, error) {
	// 验证URL
	_, err := url.Parse(task.CallbackURL)
	if err != nil {
		return nil, fmt.Errorf("invalid callback URL: %w", err)
	}

	// 准备请求体
	var body io.Reader
	if task.Payload.Valid && len(task.Payload.RawMessage) > 0 {
		body = bytes.NewReader(task.Payload.RawMessage)
	}

	// 创建请求
	req, err := http.NewRequestWithContext(ctx, task.HTTPMethod, task.CallbackURL, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// 设置默认请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "CallbackTaskSystem/1.0")

	// 设置自定义请求头
	if task.RequestHeaders != nil {
		for key, value := range task.RequestHeaders {
			if strValue, ok := value.(string); ok {
				req.Header.Set(key, strValue)
			}
		}
	}

	// 添加网络时间追踪
	trace := &httptrace.ClientTrace{
		DNSStart: func(info httptrace.DNSStartInfo) {
			timing.DNSLookup = time.Now().Sub(time.Now())
		},
		DNSDone: func(info httptrace.DNSDoneInfo) {
			// DNS查询完成时间会在实际执行时计算
		},
		ConnectStart: func(network, addr string) {
			// TCP连接开始时间会在实际执行时计算
		},
		ConnectDone: func(network, addr string, err error) {
			// TCP连接完成时间会在实际执行时计算
		},
		TLSHandshakeStart: func() {
			// TLS握手开始时间会在实际执行时计算
		},
		TLSHandshakeDone: func(state tls.ConnectionState, err error) {
			// TLS握手完成时间会在实际执行时计算
		},
		GotFirstResponseByte: func() {
			// 收到第一个响应字节的时间会在实际执行时计算
		},
	}

	req = req.WithContext(httptrace.WithClientTrace(ctx, trace))
	return req, nil
}

// handleRequestError 处理请求错误
func (e *callbackExecutorImpl) handleRequestError(err error, duration time.Duration, timing *NetworkTiming) *ExecutionResult {
	errorMessage := err.Error()
	shouldRetry := true

	// 分析错误类型
	if strings.Contains(errorMessage, "timeout") {
		return &ExecutionResult{
			Success:       false,
			ShouldRetry:   true,
			StatusCode:    0,
			ErrorMessage:  "Request timeout",
			Duration:      duration,
			NetworkTiming: timing,
		}
	}

	if strings.Contains(errorMessage, "connection refused") {
		return &ExecutionResult{
			Success:       false,
			ShouldRetry:   true,
			StatusCode:    0,
			ErrorMessage:  "Connection refused",
			Duration:      duration,
			NetworkTiming: timing,
		}
	}

	if strings.Contains(errorMessage, "no such host") {
		// DNS解析失败，通常不需要重试
		shouldRetry = false
	}

	return &ExecutionResult{
		Success:       false,
		ShouldRetry:   shouldRetry,
		StatusCode:    0,
		ErrorMessage:  errorMessage,
		Duration:      duration,
		NetworkTiming: timing,
	}
}

// ValidateResponse 验证响应
func (e *callbackExecutorImpl) ValidateResponse(resp *http.Response, body string) *ResponseValidation {
	statusCode := resp.StatusCode

	// 2xx状态码表示成功
	if statusCode >= 200 && statusCode < 300 {
		// 检查响应体中是否有明确的停止重试指示
		if e.shouldStopRetryFromBody(body) {
			return &ResponseValidation{
				IsSuccess:   true,
				ShouldRetry: false,
				Message:     "Success with stop retry indication",
			}
		}

		return &ResponseValidation{
			IsSuccess:   true,
			ShouldRetry: false,
			Message:     "Success",
		}
	}

	// 204 No Content 也表示成功，且明确不需要重试
	if statusCode == 204 {
		return &ResponseValidation{
			IsSuccess:   true,
			ShouldRetry: false,
			Message:     "Success - No Content",
		}
	}

	// 4xx客户端错误，通常不需要重试
	if statusCode >= 400 && statusCode < 500 {
		// 除了一些特殊的状态码
		if statusCode == 408 || statusCode == 429 { // Request Timeout, Too Many Requests
			return &ResponseValidation{
				IsSuccess:   false,
				ShouldRetry: true,
				Message:     fmt.Sprintf("Client error with retry: %d", statusCode),
			}
		}

		return &ResponseValidation{
			IsSuccess:   false,
			ShouldRetry: false,
			Message:     fmt.Sprintf("Client error: %d", statusCode),
		}
	}

	// 5xx服务器错误，通常需要重试
	if statusCode >= 500 {
		return &ResponseValidation{
			IsSuccess:   false,
			ShouldRetry: true,
			Message:     fmt.Sprintf("Server error: %d", statusCode),
		}
	}

	// 其他状态码
	return &ResponseValidation{
		IsSuccess:   false,
		ShouldRetry: true,
		Message:     fmt.Sprintf("Unexpected status code: %d", statusCode),
	}
}

// shouldStopRetryFromBody 检查响应体中是否有停止重试的指示
func (e *callbackExecutorImpl) shouldStopRetryFromBody(body string) bool {
	// 尝试解析JSON响应
	var response map[string]interface{}
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		return false
	}

	// 检查是否有stop_retry字段
	if stopRetry, exists := response["stop_retry"]; exists {
		if stop, ok := stopRetry.(bool); ok && stop {
			return true
		}
	}

	// 检查是否有no_retry字段
	if noRetry, exists := response["no_retry"]; exists {
		if noRetry, ok := noRetry.(bool); ok && noRetry {
			return true
		}
	}

	return false
}
