package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"message-center/driver"
	"message-center/internal/model"

	"github.com/stretchr/testify/assert"
)

// TestHTTPCallbackService_CallConsumer_Success 测试成功的HTTP回调
func TestHTTPCallbackService_CallConsumer_Success(t *testing.T) {
	// 创建测试服务器
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 验证请求
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.Equal(t, "msg-123", r.Header.Get("X-Message-ID"))
		assert.Equal(t, "test-topic", r.Header.Get("X-Topic-Name"))

		// 返回成功响应
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"message": "Processed successfully",
		})
	}))
	defer server.Close()

	// 创建服务
	service := NewHTTPCallbackService()

	// 创建测试数据
	consumer := &model.Consumers{
		Id:          "consumer-1",
		Name:        "test-consumer",
		CallbackUrl: server.URL,
		Timeout:     30,
	}

	message := &driver.Message{
		ID:        "msg-123",
		TopicName: "test-topic",
		Content:   "test content",
		Headers:   map[string]string{"test": "header"},
		Timestamp: time.Now(),
	}

	// 执行测试
	resp, err := service.CallConsumer(context.Background(), consumer, message)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.True(t, resp.Success)
	assert.False(t, resp.NeedRetry)
	assert.Equal(t, "Processed successfully", resp.Message)
}

// TestHTTPCallbackService_CallConsumer_ServerError 测试服务器错误
func TestHTTPCallbackService_CallConsumer_ServerError(t *testing.T) {
	// 创建测试服务器
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Internal Server Error"))
	}))
	defer server.Close()

	// 创建服务
	service := NewHTTPCallbackService()

	// 创建测试数据
	consumer := &model.Consumers{
		Id:          "consumer-1",
		Name:        "test-consumer",
		CallbackUrl: server.URL,
		Timeout:     30,
	}

	message := &driver.Message{
		ID:        "msg-123",
		TopicName: "test-topic",
		Content:   "test content",
		Timestamp: time.Now(),
	}

	// 执行测试
	resp, err := service.CallConsumer(context.Background(), consumer, message)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.False(t, resp.Success)
	assert.True(t, resp.NeedRetry) // 5xx错误需要重试
	assert.Contains(t, resp.Message, "Server error")
}

// TestHTTPCallbackService_CallConsumer_ClientError 测试客户端错误
func TestHTTPCallbackService_CallConsumer_ClientError(t *testing.T) {
	// 创建测试服务器
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Bad Request"))
	}))
	defer server.Close()

	// 创建服务
	service := NewHTTPCallbackService()

	// 创建测试数据
	consumer := &model.Consumers{
		Id:          "consumer-1",
		Name:        "test-consumer",
		CallbackUrl: server.URL,
		Timeout:     30,
	}

	message := &driver.Message{
		ID:        "msg-123",
		TopicName: "test-topic",
		Content:   "test content",
		Timestamp: time.Now(),
	}

	// 执行测试
	resp, err := service.CallConsumer(context.Background(), consumer, message)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.False(t, resp.Success)
	assert.False(t, resp.NeedRetry) // 4xx错误不需要重试
	assert.Contains(t, resp.Message, "Client error")
}

// TestHTTPCallbackService_CallConsumer_CustomHeaders 测试自定义Headers
func TestHTTPCallbackService_CallConsumer_CustomHeaders(t *testing.T) {
	// 创建测试服务器
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 验证自定义Headers
		assert.Equal(t, "Bearer token123", r.Header.Get("Authorization"))
		assert.Equal(t, "custom-value", r.Header.Get("X-Custom-Header"))

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	}))
	defer server.Close()

	// 创建服务
	service := NewHTTPCallbackService()

	// 创建带自定义Headers的消费者
	customHeaders := map[string]string{
		"Authorization":    "Bearer token123",
		"X-Custom-Header": "custom-value",
	}
	headersJSON, _ := json.Marshal(customHeaders)

	consumer := &model.Consumers{
		Id:          "consumer-1",
		Name:        "test-consumer",
		CallbackUrl: server.URL,
		Headers:     sql.NullString{String: string(headersJSON), Valid: true},
		Timeout:     30,
	}

	message := &driver.Message{
		ID:        "msg-123",
		TopicName: "test-topic",
		Content:   "test content",
		Timestamp: time.Now(),
	}

	// 执行测试
	resp, err := service.CallConsumer(context.Background(), consumer, message)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.True(t, resp.Success)
}

// TestHTTPCallbackService_ParseCallbackResponse_JSONResponse 测试解析JSON响应
func TestHTTPCallbackService_ParseCallbackResponse_JSONResponse(t *testing.T) {
	service := NewHTTPCallbackService()

	testCases := []struct {
		name         string
		statusCode   int
		responseBody string
		expectedResp *CallbackResponse
	}{
		{
			name:       "explicit success",
			statusCode: 200,
			responseBody: `{
				"success": true,
				"message": "Processed successfully"
			}`,
			expectedResp: &CallbackResponse{
				Success:   true,
				NeedRetry: false,
				Message:   "Processed successfully",
			},
		},
		{
			name:       "explicit failure with retry",
			statusCode: 200,
			responseBody: `{
				"success": false,
				"need_retry": true,
				"message": "Temporary failure"
			}`,
			expectedResp: &CallbackResponse{
				Success:   false,
				NeedRetry: true,
				Message:   "Temporary failure",
			},
		},
		{
			name:       "explicit failure without retry",
			statusCode: 200,
			responseBody: `{
				"success": false,
				"need_retry": false,
				"message": "Permanent failure"
			}`,
			expectedResp: &CallbackResponse{
				Success:   false,
				NeedRetry: false,
				Message:   "Permanent failure",
			},
		},
		{
			name:       "status field",
			statusCode: 200,
			responseBody: `{
				"status": "success",
				"message": "OK"
			}`,
			expectedResp: &CallbackResponse{
				Success:   true,
				NeedRetry: false,
				Message:   "OK",
			},
		},
		{
			name:       "code field",
			statusCode: 200,
			responseBody: `{
				"code": 0,
				"message": "Success"
			}`,
			expectedResp: &CallbackResponse{
				Success:   true,
				NeedRetry: false,
				Message:   "Success",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := service.parseCallbackResponse(tc.statusCode, []byte(tc.responseBody), "test-consumer")
			assert.NoError(t, err)
			assert.Equal(t, tc.expectedResp.Success, resp.Success)
			assert.Equal(t, tc.expectedResp.NeedRetry, resp.NeedRetry)
			assert.Equal(t, tc.expectedResp.Message, resp.Message)
		})
	}
}

// TestHTTPCallbackService_ParseCallbackResponse_PlainTextResponse 测试解析纯文本响应
func TestHTTPCallbackService_ParseCallbackResponse_PlainTextResponse(t *testing.T) {
	service := NewHTTPCallbackService()

	testCases := []struct {
		name         string
		responseBody string
		expectedResp *CallbackResponse
	}{
		{
			name:         "ok response",
			responseBody: "ok",
			expectedResp: &CallbackResponse{
				Success:   true,
				NeedRetry: false,
				Message:   "Success",
			},
		},
		{
			name:         "success response",
			responseBody: "success",
			expectedResp: &CallbackResponse{
				Success:   true,
				NeedRetry: false,
				Message:   "Success",
			},
		},
		{
			name:         "retry response",
			responseBody: "retry",
			expectedResp: &CallbackResponse{
				Success:   false,
				NeedRetry: true,
				Message:   "Consumer requested retry",
			},
		},
		{
			name:         "fail response",
			responseBody: "fail",
			expectedResp: &CallbackResponse{
				Success:   false,
				NeedRetry: false,
				Message:   "Consumer failed without retry",
			},
		},
		{
			name:         "unknown response",
			responseBody: "unknown",
			expectedResp: &CallbackResponse{
				Success:   true,
				NeedRetry: false,
				Message:   "Success (non-JSON response)",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := service.parseCallbackResponse(200, []byte(tc.responseBody), "test-consumer")
			assert.NoError(t, err)
			assert.Equal(t, tc.expectedResp.Success, resp.Success)
			assert.Equal(t, tc.expectedResp.NeedRetry, resp.NeedRetry)
			assert.Equal(t, tc.expectedResp.Message, resp.Message)
		})
	}
}

// TestHTTPCallbackService_CallConsumerWithRetry 测试带重试的调用
func TestHTTPCallbackService_CallConsumerWithRetry(t *testing.T) {
	callCount := 0
	
	// 创建测试服务器，前两次失败，第三次成功
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		if callCount < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte("Server Error"))
		} else {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": true,
				"message": "Success on retry",
			})
		}
	}))
	defer server.Close()

	// 创建服务
	service := NewHTTPCallbackService()

	// 创建测试数据
	consumer := &model.Consumers{
		Id:          "consumer-1",
		Name:        "test-consumer",
		CallbackUrl: server.URL,
		Timeout:     5, // 短超时用于测试
	}

	message := &driver.Message{
		ID:        "msg-123",
		TopicName: "test-topic",
		Content:   "test content",
		Timestamp: time.Now(),
	}

	// 执行测试
	resp, err := service.CallConsumerWithRetry(context.Background(), consumer, message, 3)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.True(t, resp.Success)
	assert.Equal(t, "Success on retry", resp.Message)
	assert.Equal(t, 3, callCount) // 验证重试了3次
}
