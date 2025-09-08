package model

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTaskStatus_IsValid 测试任务状态验证 - 需求1.1
func TestTaskStatus_IsValid(t *testing.T) {
	testCases := []struct {
		name     string
		status   TaskStatus
		expected bool
	}{
		{"valid pending", TaskStatusPending, true},
		{"valid running", TaskStatusRunning, true},
		{"valid completed", TaskStatusCompleted, true},
		{"valid failed", TaskStatusFailed, true},
		{"valid cancelled", TaskStatusCancelled, true},
		{"invalid empty", TaskStatus(""), false},
		{"invalid unknown", TaskStatus("unknown"), false},
		{"invalid case", TaskStatus("PENDING"), false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := tc.status.IsValid()
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestTaskStatus_CanTransitionTo 测试任务状态转换 - 需求1.1, 1.6
func TestTaskStatus_CanTransitionTo(t *testing.T) {
	testCases := []struct {
		name     string
		from     TaskStatus
		to       TaskStatus
		expected bool
	}{
		// Pending状态转换
		{"pending to running", TaskStatusPending, TaskStatusRunning, true},
		{"pending to cancelled", TaskStatusPending, TaskStatusCancelled, true},
		{"pending to completed", TaskStatusPending, TaskStatusCompleted, false},
		{"pending to failed", TaskStatusPending, TaskStatusFailed, false},

		// Running状态转换
		{"running to completed", TaskStatusRunning, TaskStatusCompleted, true},
		{"running to failed", TaskStatusRunning, TaskStatusFailed, true},
		{"running to cancelled", TaskStatusRunning, TaskStatusCancelled, true},
		{"running to pending", TaskStatusRunning, TaskStatusPending, false},

		// 终态不能转换
		{"completed to any", TaskStatusCompleted, TaskStatusRunning, false},
		{"failed to any", TaskStatusFailed, TaskStatusRunning, false},
		{"cancelled to any", TaskStatusCancelled, TaskStatusRunning, false},

		// 无效状态
		{"invalid from", TaskStatus("invalid"), TaskStatusRunning, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := tc.from.CanTransitionTo(tc.to)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestTask_Validate 测试任务验证 - 需求1.2, 1.3
func TestTask_Validate(t *testing.T) {
	// 创建有效的基础任务
	validTask := &Task{
		CallbackURL:    "https://example.com/callback",
		HTTPMethod:     "POST",
		RetryIntervals: DurationSlice{time.Minute, 5 * time.Minute},
		MaxRetries:     3,
		Timeout:        30000, // 30秒
		Priority:       5,
	}

	t.Run("valid task", func(t *testing.T) {
		err := validTask.Validate()
		assert.NoError(t, err)
	})

	// 测试无效的回调URL - 需求1.2
	t.Run("invalid callback URL", func(t *testing.T) {
		task := *validTask
		task.CallbackURL = "ht!tp://invalid-url"
		err := task.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid callback URL")
	})

	t.Run("empty callback URL", func(t *testing.T) {
		task := *validTask
		task.CallbackURL = ""
		err := task.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "callback URL is required")
	})

	t.Run("invalid URL scheme", func(t *testing.T) {
		task := *validTask
		task.CallbackURL = "ftp://example.com/callback"
		err := task.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "must use http or https scheme")
	})

	t.Run("URL without host", func(t *testing.T) {
		task := *validTask
		task.CallbackURL = "https://"
		err := task.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "must have a valid host")
	})

	// 测试无效的HTTP方法 - 需求1.2
	t.Run("invalid HTTP method", func(t *testing.T) {
		task := *validTask
		task.HTTPMethod = "GET"
		err := task.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid HTTP method")
	})

	t.Run("valid HTTP methods", func(t *testing.T) {
		validMethods := []string{"POST", "PUT", "PATCH"}
		for _, method := range validMethods {
			task := *validTask
			task.HTTPMethod = method
			err := task.Validate()
			assert.NoError(t, err, "Method %s should be valid", method)
		}
	})

	// 测试重试配置验证 - 需求1.3
	t.Run("invalid max retries - negative", func(t *testing.T) {
		task := *validTask
		task.MaxRetries = -1
		err := task.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "max_retries must be between 0 and 10")
	})

	t.Run("invalid max retries - too large", func(t *testing.T) {
		task := *validTask
		task.MaxRetries = 11
		err := task.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "max_retries must be between 0 and 10")
	})

	t.Run("valid max retries boundary", func(t *testing.T) {
		validRetries := []int{0, 1, 5, 10}
		for _, retries := range validRetries {
			task := *validTask
			task.MaxRetries = retries
			err := task.Validate()
			assert.NoError(t, err, "MaxRetries %d should be valid", retries)
		}
	})

	// 测试超时验证 - 需求1.3
	t.Run("invalid timeout - too short", func(t *testing.T) {
		task := *validTask
		task.Timeout = 500 // 0.5秒
		err := task.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "timeout must be between 1s and 5m")
	})

	t.Run("invalid timeout - too long", func(t *testing.T) {
		task := *validTask
		task.Timeout = 400000 // 超过5分钟
		err := task.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "timeout must be between 1s and 5m")
	})

	t.Run("valid timeout boundary", func(t *testing.T) {
		validTimeouts := []int64{1000, 30000, 300000} // 1秒, 30秒, 5分钟
		for _, timeout := range validTimeouts {
			task := *validTask
			task.Timeout = timeout
			err := task.Validate()
			assert.NoError(t, err, "Timeout %d should be valid", timeout)
		}
	})

	// 测试优先级验证 - 需求1.3
	t.Run("invalid priority - too low", func(t *testing.T) {
		task := *validTask
		task.Priority = 0
		err := task.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "priority must be between 1 and 10")
	})

	t.Run("invalid priority - too high", func(t *testing.T) {
		task := *validTask
		task.Priority = 11
		err := task.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "priority must be between 1 and 10")
	})

	t.Run("valid priority boundary", func(t *testing.T) {
		validPriorities := []int8{1, 5, 10}
		for _, priority := range validPriorities {
			task := *validTask
			task.Priority = priority
			err := task.Validate()
			assert.NoError(t, err, "Priority %d should be valid", priority)
		}
	})
}

// TestTask_GetCallbackHost 测试获取回调主机名 - 需求1.2
func TestTask_GetCallbackHost(t *testing.T) {
	testCases := []struct {
		name        string
		callbackURL string
		expected    string
	}{
		{"valid https URL", "https://example.com/callback", "example.com"},
		{"valid http URL", "http://api.example.com:8080/webhook", "api.example.com:8080"},
		{"URL with path", "https://subdomain.example.com/api/v1/callback", "subdomain.example.com"},
		{"invalid URL", "invalid-url", ""},
		{"empty URL", "", ""},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			task := &Task{CallbackURL: tc.callbackURL}
			result := task.GetCallbackHost()
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestTask_IsExpired 测试任务过期检查 - 需求1.4
func TestTask_IsExpired(t *testing.T) {
	now := time.Now()

	testCases := []struct {
		name      string
		createdAt time.Time
		maxAge    time.Duration
		expected  bool
	}{
		{"not expired - just created", now, time.Hour, false},
		{"not expired - within limit", now.Add(-30 * time.Minute), time.Hour, false},
		{"expired - beyond limit", now.Add(-2 * time.Hour), time.Hour, true},
		{"expired - exactly at limit", now.Add(-time.Hour), time.Hour, true},
		{"not expired - zero age", now, 0, true}, // 任何时间都超过0
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			task := &Task{CreatedAt: tc.createdAt}
			result := task.IsExpired(tc.maxAge)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestTask_GetNextRetryInterval 测试获取下次重试间隔 - 需求1.3
func TestTask_GetNextRetryInterval(t *testing.T) {
	intervals := DurationSlice{
		time.Minute,
		5 * time.Minute,
		30 * time.Minute,
		2 * time.Hour,
	}

	testCases := []struct {
		name           string
		currentRetry   int
		retryIntervals DurationSlice
		expectedDur    time.Duration
		expectedHas    bool
	}{
		{"first retry", 0, intervals, time.Minute, true},
		{"second retry", 1, intervals, 5 * time.Minute, true},
		{"third retry", 2, intervals, 30 * time.Minute, true},
		{"fourth retry", 3, intervals, 2 * time.Hour, true},
		{"no more retries", 4, intervals, 0, false},
		{"beyond retries", 10, intervals, 0, false},
		{"empty intervals", 0, DurationSlice{}, 0, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			task := &Task{
				CurrentRetry:   tc.currentRetry,
				RetryIntervals: tc.retryIntervals,
			}

			duration, hasNext := task.GetNextRetryInterval()
			assert.Equal(t, tc.expectedDur, duration)
			assert.Equal(t, tc.expectedHas, hasNext)
		})
	}
}

// TestTask_CalculateNextExecuteTime 测试计算下次执行时间 - 需求1.3
func TestTask_CalculateNextExecuteTime(t *testing.T) {
	intervals := DurationSlice{time.Minute, 5 * time.Minute}

	t.Run("has next retry", func(t *testing.T) {
		task := &Task{
			CurrentRetry:   0,
			RetryIntervals: intervals,
		}

		before := time.Now()
		nextTime := task.CalculateNextExecuteTime()
		after := time.Now()

		require.NotNil(t, nextTime)

		// 验证时间在合理范围内（考虑执行时间）
		expectedMin := before.Add(time.Minute)
		expectedMax := after.Add(time.Minute)

		assert.True(t, nextTime.After(expectedMin.Add(-time.Second)),
			"Next execute time should be after expected minimum")
		assert.True(t, nextTime.Before(expectedMax.Add(time.Second)),
			"Next execute time should be before expected maximum")
	})

	t.Run("no more retries", func(t *testing.T) {
		task := &Task{
			CurrentRetry:   2, // 超过intervals长度
			RetryIntervals: intervals,
		}

		nextTime := task.CalculateNextExecuteTime()
		assert.Nil(t, nextTime)
	})

	t.Run("empty retry intervals", func(t *testing.T) {
		task := &Task{
			CurrentRetry:   0,
			RetryIntervals: DurationSlice{},
		}

		nextTime := task.CalculateNextExecuteTime()
		assert.Nil(t, nextTime)
	})
}

// TestTask_JSONSerialization 测试任务JSON序列化
func TestTask_JSONSerialization(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	executeAt := now.Add(time.Hour)

	originalTask := &Task{
		ID:             "test-task-id",
		CallbackURL:    "https://example.com/callback",
		HTTPMethod:     "POST",
		RequestHeaders: JSONMap{"Content-Type": "application/json"},
		Payload:        NullableJSON{RawMessage: json.RawMessage(`{"order_id": "12345"}`), Valid: true},
		RetryIntervals: DurationSlice{time.Minute, 5 * time.Minute},
		MaxRetries:     3,
		Status:         TaskStatusRunning,
		ExecuteAt:      &executeAt,
		Timeout:        30000,
		Priority:       5,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	// 序列化
	jsonData, err := json.Marshal(originalTask)
	require.NoError(t, err)

	// 反序列化
	var deserializedTask Task
	err = json.Unmarshal(jsonData, &deserializedTask)
	require.NoError(t, err)

	// 验证关键字段
	assert.Equal(t, originalTask.ID, deserializedTask.ID)
	assert.Equal(t, originalTask.CallbackURL, deserializedTask.CallbackURL)
	assert.Equal(t, originalTask.Status, deserializedTask.Status)
	assert.Equal(t, originalTask.MaxRetries, deserializedTask.MaxRetries)
	assert.Equal(t, originalTask.Priority, deserializedTask.Priority)
}

// BenchmarkTask_Validate 基准测试任务验证
func BenchmarkTask_Validate(b *testing.B) {
	task := &Task{
		CallbackURL:    "https://example.com/callback",
		HTTPMethod:     "POST",
		RetryIntervals: DurationSlice{time.Minute, 5 * time.Minute},
		MaxRetries:     3,
		Timeout:        30000,
		Priority:       5,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		task.Validate()
	}
}

// BenchmarkTask_GetNextRetryInterval 基准测试获取重试间隔
func BenchmarkTask_GetNextRetryInterval(b *testing.B) {
	task := &Task{
		RetryIntervals: DurationSlice{time.Minute, 5 * time.Minute, 30 * time.Minute},
		CurrentRetry:   1,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		task.GetNextRetryInterval()
	}
}
