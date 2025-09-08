package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"message-center/driver"
	"message-center/internal/model"

	"github.com/zeromicro/go-zero/core/logx"
)

// CallbackRequest 回调请求
type CallbackRequest struct {
	MessageID    string            `json:"message_id"`
	TopicName    string            `json:"topic_name"`
	Content      string            `json:"content"`
	Headers      map[string]string `json:"headers"`
	Timestamp    string            `json:"timestamp"`
	ConsumerID   string            `json:"consumer_id"`
	ConsumerName string            `json:"consumer_name"`
}

// HTTPCallbackService HTTP回调服务
type HTTPCallbackService struct {
	httpClient *http.Client
}

// NewHTTPCallbackService 创建HTTP回调服务
func NewHTTPCallbackService() *HTTPCallbackService {
	return &HTTPCallbackService{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
			},
		},
	}
}

// CallConsumer 调用消费者回调接口
func (s *HTTPCallbackService) CallConsumer(ctx context.Context, consumer *model.Consumers, message *driver.Message) (*CallbackResponse, error) {
	// 构建回调请求
	callbackReq := &CallbackRequest{
		MessageID:    message.ID,
		TopicName:    message.TopicName,
		Content:      message.Content,
		Headers:      message.Headers,
		Timestamp:    message.Timestamp.Format(time.RFC3339),
		ConsumerID:   consumer.Id,
		ConsumerName: consumer.Name,
	}

	// 序列化请求体
	reqBody, err := json.Marshal(callbackReq)
	if err != nil {
		return nil, fmt.Errorf("marshal callback request failed: %w", err)
	}

	// 创建HTTP请求
	req, err := http.NewRequestWithContext(ctx, "POST", consumer.CallbackUrl, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("create http request failed: %w", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "MessageCenter/1.0")
	req.Header.Set("X-Message-ID", message.ID)
	req.Header.Set("X-Topic-Name", message.TopicName)
	req.Header.Set("X-Consumer-ID", consumer.Id)

	// 添加自定义Headers
	if consumer.Headers.Valid && consumer.Headers.String != "" {
		var customHeaders map[string]string
		if err := json.Unmarshal([]byte(consumer.Headers.String), &customHeaders); err == nil {
			for key, value := range customHeaders {
				req.Header.Set(key, value)
			}
		}
	}

	// 设置超时
	if consumer.Timeout > 0 {
		timeout := time.Duration(consumer.Timeout) * time.Second
		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		req = req.WithContext(ctx)
	}

	// 发送请求
	startTime := time.Now()
	resp, err := s.httpClient.Do(req)
	duration := time.Since(startTime)

	if err != nil {
		logx.Errorf("http callback failed: consumer=%s, url=%s, duration=%v, error=%v",
			consumer.Name, consumer.CallbackUrl, duration, err)

		// 网络错误通常需要重试
		return &CallbackResponse{
			Success:   false,
			NeedRetry: true,
			Message:   fmt.Sprintf("HTTP request failed: %v", err),
		}, nil
	}
	defer resp.Body.Close()

	// 读取响应体
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		logx.Errorf("read response body failed: consumer=%s, status=%d, error=%v",
			consumer.Name, resp.StatusCode, err)

		return &CallbackResponse{
			Success:   false,
			NeedRetry: true,
			Message:   fmt.Sprintf("Read response failed: %v", err),
		}, nil
	}

	logx.Infof("http callback completed: consumer=%s, status=%d, duration=%v",
		consumer.Name, resp.StatusCode, duration)

	// 解析响应
	return s.parseCallbackResponse(resp.StatusCode, respBody, consumer.Name)
}

// parseCallbackResponse 解析回调响应
func (s *HTTPCallbackService) parseCallbackResponse(statusCode int, respBody []byte, consumerName string) (*CallbackResponse, error) {
	// 根据HTTP状态码判断
	switch {
	case statusCode >= 200 && statusCode < 300:
		// 2xx 表示成功
		return s.parseSuccessResponse(respBody, consumerName)

	case statusCode >= 400 && statusCode < 500:
		// 4xx 表示客户端错误，通常不需要重试
		return &CallbackResponse{
			Success:   false,
			NeedRetry: false,
			Message:   fmt.Sprintf("Client error: HTTP %d, body: %s", statusCode, string(respBody)),
		}, nil

	case statusCode >= 500:
		// 5xx 表示服务器错误，需要重试
		return &CallbackResponse{
			Success:   false,
			NeedRetry: true,
			Message:   fmt.Sprintf("Server error: HTTP %d, body: %s", statusCode, string(respBody)),
		}, nil

	default:
		// 其他状态码
		return &CallbackResponse{
			Success:   false,
			NeedRetry: true,
			Message:   fmt.Sprintf("Unexpected status: HTTP %d, body: %s", statusCode, string(respBody)),
		}, nil
	}
}

// parseSuccessResponse 解析成功响应
func (s *HTTPCallbackService) parseSuccessResponse(respBody []byte, consumerName string) (*CallbackResponse, error) {
	// 尝试解析JSON响应
	var jsonResp struct {
		Success   *bool  `json:"success"`
		NeedRetry *bool  `json:"need_retry"`
		Message   string `json:"message"`
		Status    string `json:"status"`
		Code      int    `json:"code"`
	}

	if err := json.Unmarshal(respBody, &jsonResp); err != nil {
		// 如果不是JSON格式，根据内容判断
		bodyStr := strings.ToLower(strings.TrimSpace(string(respBody)))

		switch {
		case bodyStr == "ok" || bodyStr == "success" || bodyStr == "true":
			return &CallbackResponse{
				Success:   true,
				NeedRetry: false,
				Message:   "Success",
			}, nil

		case bodyStr == "retry" || bodyStr == "need_retry":
			return &CallbackResponse{
				Success:   false,
				NeedRetry: true,
				Message:   "Consumer requested retry",
			}, nil

		case bodyStr == "fail" || bodyStr == "failed" || bodyStr == "no_retry":
			return &CallbackResponse{
				Success:   false,
				NeedRetry: false,
				Message:   "Consumer failed without retry",
			}, nil

		default:
			// 默认认为是成功
			return &CallbackResponse{
				Success:   true,
				NeedRetry: false,
				Message:   "Success (non-JSON response)",
			}, nil
		}
	}

	// 解析JSON响应
	response := &CallbackResponse{
		Message: jsonResp.Message,
	}

	// 判断成功状态
	if jsonResp.Success != nil {
		response.Success = *jsonResp.Success
	} else if jsonResp.Status != "" {
		status := strings.ToLower(jsonResp.Status)
		response.Success = (status == "success" || status == "ok")
	} else if jsonResp.Code != 0 {
		response.Success = (jsonResp.Code == 0 || jsonResp.Code == 200)
	} else {
		// 默认认为是成功
		response.Success = true
	}

	// 判断重试状态
	if jsonResp.NeedRetry != nil {
		response.NeedRetry = *jsonResp.NeedRetry
	} else if !response.Success {
		// 如果失败但没有明确指定，默认需要重试
		response.NeedRetry = true
	}

	if response.Message == "" {
		if response.Success {
			response.Message = "Success"
		} else {
			response.Message = "Failed"
		}
	}

	return response, nil
}

// CallConsumerWithRetry 带重试的调用消费者
func (s *HTTPCallbackService) CallConsumerWithRetry(ctx context.Context, consumer *model.Consumers, message *driver.Message, maxRetries int) (*CallbackResponse, error) {
	var lastResp *CallbackResponse
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		// 创建带超时的上下文
		callCtx := ctx
		if consumer.Timeout > 0 {
			timeout := time.Duration(consumer.Timeout) * time.Second
			var cancel context.CancelFunc
			callCtx, cancel = context.WithTimeout(ctx, timeout)
			defer cancel()
		}

		resp, err := s.CallConsumer(callCtx, consumer, message)
		if err != nil {
			lastErr = err
			logx.Errorf("call consumer failed (attempt %d/%d): %v", attempt+1, maxRetries+1, err)

			if attempt < maxRetries {
				// 指数退避
				backoff := time.Duration(attempt+1) * time.Second
				time.Sleep(backoff)
				continue
			}
			return nil, lastErr
		}

		lastResp = resp

		// 如果成功或明确不需要重试，直接返回
		if resp.Success || !resp.NeedRetry {
			return resp, nil
		}

		// 如果需要重试且还有重试次数
		if attempt < maxRetries {
			logx.Infof("consumer callback failed, retrying (attempt %d/%d): %s",
				attempt+1, maxRetries+1, resp.Message)

			// 指数退避
			backoff := time.Duration(attempt+1) * time.Second
			time.Sleep(backoff)
			continue
		}

		// 重试次数用完
		break
	}

	return lastResp, nil
}
