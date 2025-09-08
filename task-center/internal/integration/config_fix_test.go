package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSimpleE2EWithConfigFix 简单的E2E测试，修复配置问题
func TestSimpleE2EWithConfigFix(t *testing.T) {
	t.Log("=== Testing Simple E2E with Config Fix ===")

	// 1. 启动服务管理器
	serviceManager := NewRealServiceManager()
	err := serviceManager.StartService()
	require.NoError(t, err, "Failed to start service")

	// 确保清理
	defer func() {
		err := serviceManager.StopService()
		if err != nil {
			t.Logf("Warning: Failed to stop service: %v", err)
		}
	}()

	// 2. 等待服务就绪
	time.Sleep(3 * time.Second)

	// 3. 验证健康检查
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(serviceManager.GetBaseURL() + "/api/v1/health")
	require.NoError(t, err, "Health check failed")
	defer resp.Body.Close()
	assert.Equal(t, 200, resp.StatusCode, "Health check should return 200")

	t.Log("Health check passed")

	// 4. 测试本地回调URL是否被允许（在test模式下）
	testPayload := map[string]interface{}{
		"callback_url":    "http://127.0.0.1:8080/test-callback", // 本地IP，应该在test模式下被允许
		"payload":         `{"test": "data"}`,
		"retry_intervals": []string{"1s", "2s"},
		"timeout":         "30s",
		"description":     "Test task for configuration validation",
	}

	payloadBytes, err := json.Marshal(testPayload)
	require.NoError(t, err)

	// 5. 创建任务API调用
	resp, err = client.Post(
		serviceManager.GetBaseURL()+"/api/v1/tasks",
		"application/json",
		bytes.NewBuffer(payloadBytes),
	)
	require.NoError(t, err, "Failed to create task")
	defer resp.Body.Close()

	// 6. 检查响应
	if resp.StatusCode != 201 {
		// 读取错误响应
		body, _ := io.ReadAll(resp.Body)
		t.Logf("Response status: %d, body: %s", resp.StatusCode, string(body))

		// 如果仍然是400错误，说明配置问题未解决
		if resp.StatusCode == 400 {
			t.Fatal("Configuration fix failed: local IP still being rejected")
		}
	}

	assert.True(t, resp.StatusCode == 200 || resp.StatusCode == 201, "Task creation should succeed with local IP in test mode")

	t.Log("Simple E2E test with config fix completed successfully")
}
