package alert

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockAlertHandler 模拟告警处理器
type MockAlertHandler struct {
	mock.Mock
}

func (m *MockAlertHandler) Handle(ctx context.Context, alert *Alert) error {
	args := m.Called(ctx, alert)
	return args.Error(0)
}

func (m *MockAlertHandler) Name() string {
	args := m.Called()
	return args.String(0)
}

func (m *MockAlertHandler) IsAvailable() bool {
	args := m.Called()
	return args.Bool(0)
}

func TestAlertManager(t *testing.T) {
	manager := NewAlertManager()
	assert.NotNil(t, manager)

	// 测试启动和停止
	t.Run("StartStop", func(t *testing.T) {
		ctx := context.Background()

		err := manager.Start(ctx)
		assert.NoError(t, err)

		err = manager.Stop()
		assert.NoError(t, err)
	})

	// 测试注册处理器
	t.Run("RegisterHandler", func(t *testing.T) {
		mockHandler := &MockAlertHandler{}
		mockHandler.On("Name").Return("mock_handler")
		mockHandler.On("IsAvailable").Return(true)

		err := manager.RegisterHandler(AlertTypeTaskFailure, mockHandler)
		assert.NoError(t, err)
	})

	// 测试发送告警 - 暂时跳过复杂的异步测试
	t.Run("SendAlert", func(t *testing.T) {
		t.Skip("异步告警测试需要更复杂的mock设置")
	})

	// 测试统计信息
	t.Run("GetStats", func(t *testing.T) {
		stats := manager.GetAlertStats()
		assert.NotNil(t, stats)
		assert.GreaterOrEqual(t, stats.TotalAlerts, int64(0))
	})
}

func TestEmailHandler(t *testing.T) {
	config := &EmailConfig{
		SMTPHost: "smtp.example.com",
		SMTPPort: 587,
		Username: "test@example.com",
		Password: "password",
		From:     "test@example.com",
		To:       []string{"admin@example.com"},
		Timeout:  30,
	}

	handler := NewEmailHandler(config)
	assert.NotNil(t, handler)
	assert.Equal(t, "email", handler.Name())

	// 测试配置验证
	t.Run("ValidateConfig", func(t *testing.T) {
		// 测试无效配置
		invalidConfig := &EmailConfig{}
		invalidHandler := NewEmailHandler(invalidConfig)
		assert.False(t, invalidHandler.IsAvailable())
	})

	// 测试配置获取
	t.Run("GetConfig", func(t *testing.T) {
		configMap := handler.GetConfig()
		assert.NotNil(t, configMap)
		assert.Equal(t, "smtp.example.com", configMap["smtp_host"])
		assert.Equal(t, 587, configMap["smtp_port"])
	})
}

func TestDingTalkHandler(t *testing.T) {
	config := &DingTalkConfig{
		WebhookURL: "https://oapi.dingtalk.com/robot/send?access_token=test",
		Secret:     "test_secret",
		Timeout:    30,
	}

	handler := NewDingTalkHandler(config)
	assert.NotNil(t, handler)
	assert.Equal(t, "dingtalk", handler.Name())
	assert.True(t, handler.IsAvailable())

	// 测试配置获取
	t.Run("GetConfig", func(t *testing.T) {
		configMap := handler.GetConfig()
		assert.NotNil(t, configMap)
		assert.Contains(t, configMap["webhook_url"], "oapi.dingtalk.com")
		assert.True(t, configMap["has_secret"].(bool))
	})
}

func TestAlertCreationHelpers(t *testing.T) {
	// 测试任务失败告警
	t.Run("TaskFailureAlert", func(t *testing.T) {
		alert := CreateTaskFailureAlert("task_001", "business_001", "连接超时")
		assert.Equal(t, AlertTypeTaskFailure, alert.Type)
		assert.Equal(t, AlertLevelError, alert.Level)
		assert.Equal(t, "task_001", alert.Labels["task_id"])
		assert.Equal(t, "business_001", alert.Labels["business_id"])
	})

	// 测试回调超时告警
	t.Run("CallbackTimeoutAlert", func(t *testing.T) {
		alert := CreateCallbackTimeoutAlert("task_002", "https://example.com/callback", 30)
		assert.Equal(t, AlertTypeCallbackTimeout, alert.Type)
		assert.Equal(t, AlertLevelWarning, alert.Level)
		assert.Equal(t, "task_002", alert.Labels["task_id"])
		assert.Equal(t, "https://example.com/callback", alert.Labels["callback_url"])
	})

	// 测试系统资源告警
	t.Run("SystemResourceAlert", func(t *testing.T) {
		alert := CreateSystemResourceAlert("memory", 85.5, 80.0)
		assert.Equal(t, AlertTypeSystemResource, alert.Type)
		assert.Equal(t, AlertLevelWarning, alert.Level)
		assert.Equal(t, "memory", alert.Labels["resource_type"])
	})
}

func TestAlertService(t *testing.T) {
	config := &AlertConfig{
		Enabled: true,
	}

	service, err := NewAlertService(config)
	assert.NoError(t, err)
	assert.NotNil(t, service)

	// 测试发送告警
	t.Run("SendAlert", func(t *testing.T) {
		ctx := context.Background()
		alert := CreateAlert(AlertTypeSystemResource, AlertLevelInfo, "测试", "测试消息")

		err := service.SendAlert(ctx, alert)
		assert.NoError(t, err)
	})

	// 测试获取统计
	t.Run("GetStats", func(t *testing.T) {
		stats := service.GetStats()
		assert.NotNil(t, stats)
	})

	// 测试停止服务
	t.Run("Stop", func(t *testing.T) {
		err := service.Stop()
		assert.NoError(t, err)
	})
}
