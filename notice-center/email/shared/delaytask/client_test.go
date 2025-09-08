package delaytask

import (
	"context"
	"testing"
	"time"

	"email-service/shared/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMockDelayTaskService(t *testing.T) {
	service := NewMockDelayTaskService()
	ctx := context.Background()

	// 测试创建任务
	t.Run("CreateTask", func(t *testing.T) {
		req := &CreateTaskRequest{
			TaskID:      "test-task-1",
			DelayTime:   1 * time.Second,
			CallbackURL: "http://localhost:8081/api/v1/email/callback",
			Data: map[string]interface{}{
				"task_id": "test-task-1",
				"to":      []string{"test@example.com"},
				"subject": "Test Email",
				"content": "This is a test email",
			},
			MaxRetries: 3,
			RetryDelay: 5 * time.Minute,
		}

		resp, err := service.CreateTask(ctx, req)
		require.NoError(t, err)
		assert.True(t, resp.Success)
		assert.Equal(t, "test-task-1", resp.TaskID)
		assert.NotZero(t, resp.ScheduleTime)
	})

	// 测试查询任务
	t.Run("QueryTask", func(t *testing.T) {
		resp, err := service.QueryTask(ctx, "test-task-1")
		require.NoError(t, err)
		assert.True(t, resp.Success)
		assert.Equal(t, "test-task-1", resp.TaskID)
		assert.Equal(t, "pending", resp.Status)
	})

	// 测试取消任务
	t.Run("CancelTask", func(t *testing.T) {
		resp, err := service.CancelTask(ctx, "test-task-1")
		require.NoError(t, err)
		assert.True(t, resp.Success)

		// 验证任务状态已更新
		queryResp, err := service.QueryTask(ctx, "test-task-1")
		require.NoError(t, err)
		assert.Equal(t, "cancelled", queryResp.Status)
	})

	// 测试健康检查
	t.Run("HealthCheck", func(t *testing.T) {
		err := service.HealthCheck(ctx)
		assert.NoError(t, err)
	})
}

func TestCreateEmailTask(t *testing.T) {
	service := NewMockDelayTaskService()
	ctx := context.Background()

	emailData := &EmailTaskData{
		TaskID:      "email-task-1",
		To:          []string{"user@example.com"},
		Cc:          []string{"cc@example.com"},
		Subject:     "Test Email",
		Content:     "This is a test email content",
		ContentType: "html",
		Priority:    3,
		Platform:    "gmail",
		CreatedAt:   time.Now(),
	}

	resp, err := CreateEmailTask(
		service,
		ctx,
		"email-task-1",
		5*time.Minute,
		"http://localhost:8081/api/v1/email/callback",
		emailData,
	)

	require.NoError(t, err)
	assert.True(t, resp.Success)
	assert.Equal(t, "email-task-1", resp.TaskID)
}

func TestParseEmailTaskData(t *testing.T) {
	data := map[string]interface{}{
		"task_id":      "test-task",
		"to":           []interface{"user@example.com", "user2@example.com"},
		"cc":           []interface{}{"cc@example.com"},
		"subject":      "Test Subject",
		"content":      "Test Content",
		"content_type": "html",
		"priority":     float64(3),
		"platform":     "gmail",
		"created_at":   time.Now().Format(time.RFC3339),
	}

	emailData, err := ParseEmailTaskData(data)
	require.NoError(t, err)

	assert.Equal(t, "test-task", emailData.TaskID)
	assert.Equal(t, []string{"user@example.com", "user2@example.com"}, emailData.To)
	assert.Equal(t, []string{"cc@example.com"}, emailData.Cc)
	assert.Equal(t, "Test Subject", emailData.Subject)
	assert.Equal(t, "Test Content", emailData.Content)
	assert.Equal(t, "html", emailData.ContentType)
	assert.Equal(t, 3, emailData.Priority)
	assert.Equal(t, "gmail", emailData.Platform)
}

func TestDelayTaskFactory(t *testing.T) {
	cfg := config.DelayTaskConfig{
		BaseURL: "http://localhost:8090",
		Timeout: 30,
		APIKey:  "test-api-key",
	}

	// 测试创建Mock服务
	mockService := NewDelayTaskService(ServiceTypeMock, cfg)
	assert.NotNil(t, mockService)
	assert.IsType(t, &MockDelayTaskService{}, mockService)

	// 测试创建HTTP客户端
	httpService := NewDelayTaskService(ServiceTypeHTTP, cfg)
	assert.NotNil(t, httpService)
	assert.IsType(t, &DelayTaskClient{}, httpService)
}

func TestTaskScheduling(t *testing.T) {
	service := NewMockDelayTaskService()
	ctx := context.Background()

	// 创建一个短延时任务
	req := &CreateTaskRequest{
		TaskID:      "schedule-test",
		DelayTime:   100 * time.Millisecond,
		CallbackURL: "http://localhost:8081/api/v1/email/callback",
		Data: map[string]interface{}{
			"task_id": "schedule-test",
			"to":      []string{"test@example.com"},
			"subject": "Scheduled Test",
			"content": "This is a scheduled test",
		},
	}

	// 创建任务
	_, err := service.CreateTask(ctx, req)
	require.NoError(t, err)

	// 立即查询，应该是pending状态
	resp, err := service.QueryTask(ctx, "schedule-test")
	require.NoError(t, err)
	assert.Equal(t, "pending", resp.Status)

	// 等待任务执行
	time.Sleep(200 * time.Millisecond)

	// 再次查询，应该是completed状态
	resp, err = service.QueryTask(ctx, "schedule-test")
	require.NoError(t, err)
	assert.Equal(t, "completed", resp.Status)
	assert.NotZero(t, resp.ExecuteTime)
}
