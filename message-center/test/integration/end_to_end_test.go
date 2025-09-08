package integration

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"message-center/driver"
	"message-center/internal/model"
	"message-center/internal/service"
	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCompleteMessageFlow 测试完整的消息流程
func TestCompleteMessageFlow(t *testing.T) {
	// 创建测试服务上下文
	ctx := createTestServiceContext(t)
	require.NotNil(t, ctx)

	// 测试场景1: 生产任务 -> 消费任务 -> 回调业务 -> 完成任务
	t.Run("Complete Success Flow", func(t *testing.T) {
		testCompleteSuccessFlow(t, ctx)
	})

	// 测试场景2: 生产任务 -> 消费任务 -> 回调业务异常 -> 重试任务
	t.Run("Complete Retry Flow", func(t *testing.T) {
		testCompleteRetryFlow(t, ctx)
	})
}

// testCompleteSuccessFlow 测试完整的成功流程
func testCompleteSuccessFlow(t *testing.T, svcCtx *svc.ServiceContext) {
	// 步骤1: 准备测试数据
	topicID := uuid.New().String()
	consumerID := uuid.New().String()
	messageID := uuid.New().String()

	// 创建回调结果跟踪
	callbackResults := make(map[string]CallbackResult)
	var mu sync.Mutex

	// 步骤2: 创建成功的HTTP回调服务器
	successServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		var req service.CallbackRequest
		json.NewDecoder(r.Body).Decode(&req)

		// 记录回调结果
		callbackResults[req.MessageID] = CallbackResult{
			MessageID:    req.MessageID,
			ConsumerID:   req.ConsumerID,
			Status:       "success",
			CallbackAt:   time.Now(),
			AttemptCount: 1,
		}

		t.Logf("✅ 业务回调成功: MessageID=%s, ConsumerID=%s", req.MessageID, req.ConsumerID)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"message": "Message processed successfully",
		})
	}))
	defer successServer.Close()

	// 步骤3: 创建Topic和Consumer
	topic := &model.Topics{
		Id:            topicID,
		Name:          "test-success-topic",
		QueueDriver:   "redis",
		MaxRetryCount: 3,
		Status:        "active",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	consumer := &model.Consumers{
		Id:          consumerID,
		TopicId:     topicID,
		Name:        "test-success-consumer",
		CallbackUrl: successServer.URL,
		Timeout:     30,
		Status:      "active",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// 插入测试数据到数据库
	_, err := svcCtx.TopicsModel.Insert(context.Background(), topic)
	require.NoError(t, err)
	t.Logf("📝 Topic创建成功: %s", topic.Name)

	_, err = svcCtx.ConsumersModel.Insert(context.Background(), consumer)
	require.NoError(t, err)
	t.Logf("📝 Consumer创建成功: %s", consumer.Name)

	// 步骤4: 生产任务 - 发布消息
	message := &model.Messages{
		Id:        messageID,
		TopicId:   topicID,
		Content:   "Test message for complete success flow",
		Headers:   sql.NullString{String: `{"test":"success"}`, Valid: true},
		TraceId:   sql.NullString{String: "trace-success-" + uuid.New().String(), Valid: true},
		Source:    sql.NullString{String: "integration-test", Valid: true},
		CreatedAt: time.Now(),
	}

	_, err = svcCtx.MessagesModel.Insert(context.Background(), message)
	require.NoError(t, err)
	t.Logf("🚀 消息生产成功: MessageID=%s", messageID)

	// 步骤5: 消费任务 - 模拟消息消费
	driverMessage := &driver.Message{
		ID:        messageID,
		TopicName: topic.Name,
		Content:   message.Content,
		Headers:   map[string]string{"test": "success"},
		Timestamp: message.CreatedAt,
	}

	// 使用消息消费服务处理消息
	if consumerService, ok := svcCtx.ConsumerService.(*service.DefaultMessageConsumerService); ok {
		err = consumerService.HandleTopicMessage(context.Background(), topic.Name, driverMessage)
		require.NoError(t, err)
		t.Logf("📨 消息消费成功: MessageID=%s", messageID)
	} else {
		t.Skip("ConsumerService类型不匹配，跳过消息处理测试")
	}

	// 步骤6: 验证回调业务执行
	time.Sleep(2 * time.Second) // 等待异步处理完成

	mu.Lock()
	result, exists := callbackResults[messageID]
	mu.Unlock()

	require.True(t, exists, "回调结果应该存在")
	assert.Equal(t, "success", result.Status)
	assert.Equal(t, messageID, result.MessageID)
	assert.Equal(t, consumerID, result.ConsumerID)
	t.Logf("✅ 回调业务验证成功: Status=%s", result.Status)

	// 步骤7: 验证任务完成 - 检查消息处理状态
	processStatus, err := svcCtx.MessageProcessStatusModel.FindOneByMessageId(context.Background(), messageID)
	require.NoError(t, err)

	// 验证消息已被ACK
	assert.True(t, processStatus.IsAcked, "消息应该已被ACK")
	assert.Equal(t, int64(1), processStatus.SuccessConsumers, "应该有1个成功的消费者")
	assert.Equal(t, int64(0), processStatus.FailedConsumers, "应该没有失败的消费者")
	t.Logf("🎯 任务完成验证成功: IsAcked=%v, SuccessConsumers=%d", processStatus.IsAcked, processStatus.SuccessConsumers)

	t.Log("🎉 完整成功流程测试通过!")
}

// testCompleteRetryFlow 测试完整的重试流程
func testCompleteRetryFlow(t *testing.T, svcCtx *svc.ServiceContext) {
	// 步骤1: 准备测试数据
	topicID := uuid.New().String()
	consumerID := uuid.New().String()
	messageID := uuid.New().String()

	// 创建回调结果跟踪
	callbackResults := make(map[string][]CallbackResult)
	var mu sync.Mutex
	attemptCount := 0

	// 步骤2: 创建失败然后成功的HTTP回调服务器
	retryServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		var req service.CallbackRequest
		json.NewDecoder(r.Body).Decode(&req)

		attemptCount++

		// 前2次失败，第3次成功
		if attemptCount <= 2 {
			// 记录失败的回调结果
			if callbackResults[req.MessageID] == nil {
				callbackResults[req.MessageID] = make([]CallbackResult, 0)
			}
			callbackResults[req.MessageID] = append(callbackResults[req.MessageID], CallbackResult{
				MessageID:    req.MessageID,
				ConsumerID:   req.ConsumerID,
				Status:       "failed",
				CallbackAt:   time.Now(),
				AttemptCount: attemptCount,
				ErrorMessage: "Simulated temporary failure",
			})

			t.Logf("❌ 业务回调失败 (第%d次): MessageID=%s, ConsumerID=%s", attemptCount, req.MessageID, req.ConsumerID)

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success":    false,
				"need_retry": true,
				"message":    "Temporary failure, please retry",
			})
		} else {
			// 第3次成功
			if callbackResults[req.MessageID] == nil {
				callbackResults[req.MessageID] = make([]CallbackResult, 0)
			}
			callbackResults[req.MessageID] = append(callbackResults[req.MessageID], CallbackResult{
				MessageID:    req.MessageID,
				ConsumerID:   req.ConsumerID,
				Status:       "success",
				CallbackAt:   time.Now(),
				AttemptCount: attemptCount,
			})

			t.Logf("✅ 业务回调成功 (第%d次重试后): MessageID=%s, ConsumerID=%s", attemptCount, req.MessageID, req.ConsumerID)

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": true,
				"message": "Message processed successfully after retry",
			})
		}
	}))
	defer retryServer.Close()

	// 步骤3: 创建Topic和Consumer
	topic := &model.Topics{
		Id:            topicID,
		Name:          "test-retry-topic",
		QueueDriver:   "redis",
		MaxRetryCount: 3,
		Status:        "active",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	consumer := &model.Consumers{
		Id:          consumerID,
		TopicId:     topicID,
		Name:        "test-retry-consumer",
		CallbackUrl: retryServer.URL,
		Timeout:     30,
		Status:      "active",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// 插入测试数据到数据库
	_, err := svcCtx.TopicsModel.Insert(context.Background(), topic)
	require.NoError(t, err)
	t.Logf("📝 Topic创建成功: %s", topic.Name)

	_, err = svcCtx.ConsumersModel.Insert(context.Background(), consumer)
	require.NoError(t, err)
	t.Logf("📝 Consumer创建成功: %s", consumer.Name)

	// 步骤4: 生产任务 - 发布消息
	message := &model.Messages{
		Id:        messageID,
		TopicId:   topicID,
		Content:   "Test message for complete retry flow",
		Headers:   sql.NullString{String: `{"test":"retry"}`, Valid: true},
		TraceId:   sql.NullString{String: "trace-retry-" + uuid.New().String(), Valid: true},
		Source:    sql.NullString{String: "integration-test", Valid: true},
		CreatedAt: time.Now(),
	}

	_, err = svcCtx.MessagesModel.Insert(context.Background(), message)
	require.NoError(t, err)
	t.Logf("🚀 消息生产成功: MessageID=%s", messageID)

	// 步骤5: 消费任务 - 模拟消息消费（第一次失败）
	driverMessage := &driver.Message{
		ID:        messageID,
		TopicName: topic.Name,
		Content:   message.Content,
		Headers:   map[string]string{"test": "retry"},
		Timestamp: message.CreatedAt,
	}

	// 使用消息消费服务处理消息（第一次）
	consumerService := svcCtx.ConsumerService.(*service.DefaultMessageConsumerService)
	err = consumerService.HandleTopicMessage(context.Background(), topic.Name, driverMessage)
	// 第一次可能会失败，这是预期的
	t.Logf("📨 消息消费执行 (第1次): MessageID=%s", messageID)

	// 步骤6: 模拟重试任务
	time.Sleep(1 * time.Second) // 等待第一次处理完成

	// 模拟重试回调（第2次）
	retryCallback := &types.RetryCallbackRequest{
		MessageId:  messageID,
		ConsumerId: consumerID,
		TaskId:     uuid.New().String(),
		RetryCount: 1,
	}

	err = svcCtx.RetryCallbackService.HandleRetryCallback(context.Background(), retryCallback)
	t.Logf("🔄 重试任务执行 (第2次): MessageID=%s", messageID)

	time.Sleep(1 * time.Second) // 等待第二次处理完成

	// 模拟重试回调（第3次）
	retryCallback.RetryCount = 2
	err = svcCtx.RetryCallbackService.HandleRetryCallback(context.Background(), retryCallback)
	t.Logf("🔄 重试任务执行 (第3次): MessageID=%s", messageID)

	// 步骤7: 验证重试流程
	time.Sleep(2 * time.Second) // 等待所有异步处理完成

	mu.Lock()
	results := callbackResults[messageID]
	mu.Unlock()

	require.True(t, len(results) >= 3, "应该至少有3次回调尝试")

	// 验证前两次失败
	assert.Equal(t, "failed", results[0].Status)
	assert.Equal(t, "failed", results[1].Status)
	// 验证第三次成功
	assert.Equal(t, "success", results[2].Status)

	t.Logf("🔄 重试流程验证成功: 总尝试次数=%d, 最终状态=%s", len(results), results[len(results)-1].Status)

	t.Log("🎉 完整重试流程测试通过!")
}

// CallbackResult 回调结果结构
type CallbackResult struct {
	MessageID    string    `json:"message_id"`
	ConsumerID   string    `json:"consumer_id"`
	Status       string    `json:"status"` // success, failed
	CallbackAt   time.Time `json:"callback_at"`
	AttemptCount int       `json:"attempt_count"`
	ErrorMessage string    `json:"error_message,omitempty"`
}
