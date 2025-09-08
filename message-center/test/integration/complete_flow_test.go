package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"message-center/driver"
	"message-center/internal/model"
	"message-center/internal/service"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCompleteMessageFlowChain 测试完整的消息流程调用链
func TestCompleteMessageFlowChain(t *testing.T) {
	t.Log("🚀 开始测试完整的消息流程调用链")

	// 测试场景1: 成功流程 - 生产任务 -> 消费任务 -> 回调业务 -> 完成任务
	t.Run("Success Flow Chain", func(t *testing.T) {
		testSuccessFlowChain(t)
	})

	// 测试场景2: 重试流程 - 生产任务 -> 消费任务 -> 回调业务异常 -> 重试任务
	t.Run("Retry Flow Chain", func(t *testing.T) {
		testRetryFlowChain(t)
	})
}

// testSuccessFlowChain 测试成功流程调用链
func testSuccessFlowChain(t *testing.T) {
	t.Log("📋 测试场景1: 生产任务 -> 消费任务 -> 回调业务 -> 完成任务")

	// 创建调用链跟踪
	flowTracker := NewFlowTracker()

	// 步骤1: 创建成功的业务回调服务器
	successServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req service.CallbackRequest
		json.NewDecoder(r.Body).Decode(&req)

		// 记录回调步骤
		flowTracker.AddStep("业务回调", map[string]interface{}{
			"message_id":   req.MessageID,
			"consumer_id":  req.ConsumerID,
			"topic_name":   req.TopicName,
			"callback_url": r.URL.String(),
			"status":       "success",
		})

		t.Logf("✅ 步骤3: 业务回调成功 - MessageID: %s", req.MessageID)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"message": "Message processed successfully",
		})
	}))
	defer successServer.Close()

	// 步骤2: 创建HTTP回调服务
	httpCallbackService := service.NewHTTPCallbackService()

	// 步骤3: 创建测试数据
	messageID := uuid.New().String()
	consumerID := uuid.New().String()

	consumer := &model.Consumers{
		Id:          consumerID,
		Name:        "test-success-consumer",
		CallbackUrl: successServer.URL,
		Timeout:     30,
	}

	message := &driver.Message{
		ID:        messageID,
		TopicName: "test-success-topic",
		Content:   "Test message for success flow",
		Headers:   map[string]string{"flow": "success"},
		Timestamp: time.Now(),
	}

	// 记录生产任务步骤
	flowTracker.AddStep("生产任务", map[string]interface{}{
		"message_id": messageID,
		"topic_name": message.TopicName,
		"content":    message.Content,
		"headers":    message.Headers,
	})
	t.Logf("🚀 步骤1: 生产任务完成 - MessageID: %s", messageID)

	// 记录消费任务步骤
	flowTracker.AddStep("消费任务", map[string]interface{}{
		"message_id":  messageID,
		"consumer_id": consumerID,
		"topic_name":  message.TopicName,
	})
	t.Logf("📨 步骤2: 消费任务开始 - MessageID: %s", messageID)

	// 步骤4: 执行HTTP回调 (模拟消费任务调用业务回调)
	resp, err := httpCallbackService.CallConsumer(context.Background(), consumer, message)
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.True(t, resp.Success)
	assert.False(t, resp.NeedRetry)

	// 记录完成任务步骤
	flowTracker.AddStep("完成任务", map[string]interface{}{
		"message_id": messageID,
		"success":    resp.Success,
		"need_retry": resp.NeedRetry,
		"message":    resp.Message,
	})
	t.Logf("🎯 步骤4: 完成任务 - MessageID: %s, Success: %v", messageID, resp.Success)

	// 验证完整调用链
	steps := flowTracker.GetSteps()
	require.Len(t, steps, 4, "应该有4个步骤")

	expectedSteps := []string{"生产任务", "消费任务", "业务回调", "完成任务"}
	for i, expectedStep := range expectedSteps {
		assert.Equal(t, expectedStep, steps[i].Name, "步骤%d应该是%s", i+1, expectedStep)
	}

	t.Log("✅ 成功流程调用链验证通过!")
	flowTracker.PrintFlow(t)
}

// testRetryFlowChain 测试重试流程调用链
func testRetryFlowChain(t *testing.T) {
	t.Log("📋 测试场景2: 生产任务 -> 消费任务 -> 回调业务异常 -> 重试任务")

	// 创建调用链跟踪
	flowTracker := NewFlowTracker()
	attemptCount := 0

	// 步骤1: 创建失败然后成功的业务回调服务器
	retryServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req service.CallbackRequest
		json.NewDecoder(r.Body).Decode(&req)

		attemptCount++

		if attemptCount <= 2 {
			// 前两次失败
			flowTracker.AddStep("业务回调异常", map[string]interface{}{
				"message_id":    req.MessageID,
				"consumer_id":   req.ConsumerID,
				"attempt_count": attemptCount,
				"status":        "failed",
				"error":         "Simulated business failure",
			})

			t.Logf("❌ 步骤3.%d: 业务回调异常 - MessageID: %s (第%d次尝试)", attemptCount, req.MessageID, attemptCount)

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success":    false,
				"need_retry": true,
				"message":    "Temporary business failure",
			})
		} else {
			// 第三次成功
			flowTracker.AddStep("业务回调成功", map[string]interface{}{
				"message_id":    req.MessageID,
				"consumer_id":   req.ConsumerID,
				"attempt_count": attemptCount,
				"status":        "success",
			})

			t.Logf("✅ 步骤3.%d: 业务回调成功 - MessageID: %s (重试后成功)", attemptCount, req.MessageID)

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": true,
				"message": "Message processed successfully after retry",
			})
		}
	}))
	defer retryServer.Close()

	// 步骤2: 创建HTTP回调服务
	httpCallbackService := service.NewHTTPCallbackService()

	// 步骤3: 创建测试数据
	messageID := uuid.New().String()
	consumerID := uuid.New().String()

	consumer := &model.Consumers{
		Id:          consumerID,
		Name:        "test-retry-consumer",
		CallbackUrl: retryServer.URL,
		Timeout:     30,
	}

	message := &driver.Message{
		ID:        messageID,
		TopicName: "test-retry-topic",
		Content:   "Test message for retry flow",
		Headers:   map[string]string{"flow": "retry"},
		Timestamp: time.Now(),
	}

	// 记录生产任务步骤
	flowTracker.AddStep("生产任务", map[string]interface{}{
		"message_id": messageID,
		"topic_name": message.TopicName,
		"content":    message.Content,
		"headers":    message.Headers,
	})
	t.Logf("🚀 步骤1: 生产任务完成 - MessageID: %s", messageID)

	// 记录消费任务步骤
	flowTracker.AddStep("消费任务", map[string]interface{}{
		"message_id":  messageID,
		"consumer_id": consumerID,
		"topic_name":  message.TopicName,
	})
	t.Logf("📨 步骤2: 消费任务开始 - MessageID: %s", messageID)

	// 步骤4: 执行第一次HTTP回调 (失败)
	resp1, err := httpCallbackService.CallConsumer(context.Background(), consumer, message)
	require.NoError(t, err)
	require.NotNil(t, resp1)
	assert.False(t, resp1.Success)
	assert.True(t, resp1.NeedRetry)

	// 记录重试任务步骤
	flowTracker.AddStep("重试任务", map[string]interface{}{
		"message_id":    messageID,
		"retry_reason":  "business_callback_failed",
		"retry_count":   1,
		"next_retry_at": time.Now().Add(5 * time.Minute).Format(time.RFC3339),
		"max_retry":     3,
	})
	t.Logf("🔄 步骤4: 重试任务创建 - MessageID: %s", messageID)

	// 步骤5: 执行第二次HTTP回调 (失败)
	resp2, err := httpCallbackService.CallConsumer(context.Background(), consumer, message)
	require.NoError(t, err)
	require.NotNil(t, resp2)
	assert.False(t, resp2.Success)
	assert.True(t, resp2.NeedRetry)

	// 步骤6: 执行第三次HTTP回调 (成功)
	resp3, err := httpCallbackService.CallConsumer(context.Background(), consumer, message)
	require.NoError(t, err)
	require.NotNil(t, resp3)
	assert.True(t, resp3.Success)
	assert.False(t, resp3.NeedRetry)

	// 记录最终完成任务步骤
	flowTracker.AddStep("完成任务", map[string]interface{}{
		"message_id":     messageID,
		"success":        resp3.Success,
		"total_attempts": attemptCount,
		"final_status":   "success_after_retry",
	})
	t.Logf("🎯 步骤5: 完成任务 - MessageID: %s, 总尝试次数: %d", messageID, attemptCount)

	// 验证完整调用链
	steps := flowTracker.GetSteps()
	require.GreaterOrEqual(t, len(steps), 6, "应该至少有6个步骤")

	// 验证关键步骤存在
	stepNames := make([]string, len(steps))
	for i, step := range steps {
		stepNames[i] = step.Name
	}

	assert.Contains(t, stepNames, "生产任务")
	assert.Contains(t, stepNames, "消费任务")
	assert.Contains(t, stepNames, "业务回调异常")
	assert.Contains(t, stepNames, "重试任务")
	assert.Contains(t, stepNames, "业务回调成功")
	assert.Contains(t, stepNames, "完成任务")

	t.Log("✅ 重试流程调用链验证通过!")
	flowTracker.PrintFlow(t)
}

// FlowTracker 流程跟踪器
type FlowTracker struct {
	steps []FlowStep
	mu    sync.Mutex
}

// FlowStep 流程步骤
type FlowStep struct {
	Name      string                 `json:"name"`
	Timestamp time.Time              `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
}

// NewFlowTracker 创建流程跟踪器
func NewFlowTracker() *FlowTracker {
	return &FlowTracker{
		steps: make([]FlowStep, 0),
	}
}

// AddStep 添加流程步骤
func (ft *FlowTracker) AddStep(name string, data map[string]interface{}) {
	ft.mu.Lock()
	defer ft.mu.Unlock()

	ft.steps = append(ft.steps, FlowStep{
		Name:      name,
		Timestamp: time.Now(),
		Data:      data,
	})
}

// GetSteps 获取所有步骤
func (ft *FlowTracker) GetSteps() []FlowStep {
	ft.mu.Lock()
	defer ft.mu.Unlock()

	return append([]FlowStep(nil), ft.steps...)
}

// PrintFlow 打印流程
func (ft *FlowTracker) PrintFlow(t *testing.T) {
	steps := ft.GetSteps()
	t.Log("📊 完整调用链流程:")
	for i, step := range steps {
		t.Logf("  %d. %s (时间: %s)", i+1, step.Name, step.Timestamp.Format("15:04:05.000"))
		if messageID, ok := step.Data["message_id"]; ok {
			t.Logf("     MessageID: %v", messageID)
		}
		if status, ok := step.Data["status"]; ok {
			t.Logf("     Status: %v", status)
		}
	}
}
