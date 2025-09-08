package integration

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	"task-center/internal/model"
)

// RealEndToEndTestSuite 真实端到端测试套件
type RealEndToEndTestSuite struct {
	suite.Suite
	serviceManager *RealServiceManager
	mockServer     *MockCallbackServer
	apiClient      *APIClient
	logCollector   *LogCollector
	ctx            context.Context
	cancel         context.CancelFunc
}

// SetupSuite 测试套件初始化
func (suite *RealEndToEndTestSuite) SetupSuite() {
	suite.ctx, suite.cancel = context.WithCancel(context.Background())

	// 1. 启动Mock回调服务器
	suite.mockServer = NewMockCallbackServer()
	suite.T().Logf("Mock callback server started at: %s", suite.mockServer.server.URL)

	// 2. 启动真实的Task-Center服务
	suite.serviceManager = NewRealServiceManager()
	err := suite.serviceManager.StartService()
	suite.Require().NoError(err, "Failed to start Task-Center service")
	suite.T().Logf("Task-Center service started at: %s", suite.serviceManager.GetBaseURL())

	// 3. 初始化API客户端
	suite.apiClient = NewAPIClient(suite.serviceManager.GetBaseURL())

	// 4. 验证服务健康状态
	err = suite.apiClient.HealthCheck()
	suite.Require().NoError(err, "Service health check failed")

	// 5. 初始化日志收集器
	suite.logCollector = NewLogCollector()
	// 注意：这里我们从stdout收集日志，实际项目中可能需要从日志文件收集

	suite.T().Log("Real E2E test suite setup completed")
}

// TearDownSuite 测试套件清理
func (suite *RealEndToEndTestSuite) TearDownSuite() {
	suite.T().Log("Cleaning up Real E2E test suite...")

	// 停止日志收集
	if suite.logCollector != nil {
		suite.logCollector.StopCollecting()
	}

	// 停止服务
	if suite.serviceManager != nil {
		err := suite.serviceManager.StopService()
		if err != nil {
			suite.T().Logf("Warning: Failed to stop service: %v", err)
		}
	}

	// 关闭Mock服务器
	if suite.mockServer != nil {
		suite.mockServer.Close()
	}

	// 取消上下文
	if suite.cancel != nil {
		suite.cancel()
	}

	suite.T().Log("Real E2E test suite cleanup completed")
}

// SetupTest 每个测试前的准备
func (suite *RealEndToEndTestSuite) SetupTest() {
	// 清空Mock服务器的历史记录
	suite.mockServer.ClearHistory()
	suite.mockServer.ClearScenarios()

	// 清空日志收集器
	suite.logCollector.ClearLogs()
}

// TearDownTest 每个测试后的清理
func (suite *RealEndToEndTestSuite) TearDownTest() {
	// 这里可以添加每个测试后的清理逻辑
}

// TestSuccessOnFirstCallback 测试一次回调成功场景
func (suite *RealEndToEndTestSuite) TestSuccessOnFirstCallback() {
	suite.T().Log("=== Testing Success On First Callback ===")

	// 1. 生成唯一的任务ID
	taskID := "test_success_first_" + uuid.New().String()[:8]

	// 2. 设置Mock服务器场景
	callbackURL := suite.mockServer.GetCallbackURL(taskID)
	suite.mockServer.SetupSuccessOnFirstTry(taskID)
	suite.T().Logf("Setup callback URL: %s", callbackURL)

	// 3. 通过API创建任务
	task := &CreateTaskRequest{
		CallbackURL:    callbackURL,
		Payload:        `{"test": "success_data", "scenario": "first_try"}`,
		RetryIntervals: []string{"1s", "2s", "4s"},
		Timeout:        "30s",
		Description:    "Test success on first callback",
	}

	createdTask, err := suite.apiClient.CreateTask(task)
	suite.Require().NoError(err, "Failed to create task")
	suite.Equal(model.TaskStatusPending, createdTask.Status)
	suite.T().Logf("Task created: %s, status: %s", createdTask.ID, createdTask.Status)

	// 4. 等待系统自然处理任务
	finalTask := suite.waitForTaskCompletion(taskID, 30*time.Second)
	suite.Require().NotNil(finalTask, "Task should be completed")

	// 5. 验证最终状态
	suite.Equal(model.TaskStatusCompleted, finalTask.Status)
	suite.NotNil(finalTask.CompletedAt)
	suite.Equal(0, finalTask.RetryCount, "Should have no retries for first-try success")
	suite.T().Logf("Task completed: %s, retry_count: %d", finalTask.ID, finalTask.RetryCount)

	// 6. 验证回调历史
	callHistory := suite.mockServer.GetCallHistory(taskID)
	suite.Require().Len(callHistory, 1, "Should have exactly one callback")
	suite.Equal(200, callHistory[0].Response.StatusCode)
	suite.Equal("POST", callHistory[0].Method)
	suite.T().Logf("Callback history verified: %d calls", len(callHistory))

	// 7. 验证回调载荷
	suite.Contains(callHistory[0].Body, "success_data")
	suite.Contains(callHistory[0].Body, "first_try")

	// 8. 验证执行日志（如果有的话）
	suite.T().Log("Success on first callback test completed successfully")
}

// TestFailThenSuccessCallback 测试先失败再成功场景
func (suite *RealEndToEndTestSuite) TestFailThenSuccessCallback() {
	suite.T().Log("=== Testing Fail Then Success Callback ===")

	// 1. 生成唯一的任务ID
	taskID := "test_fail_then_success_" + uuid.New().String()[:8]

	// 2. 设置Mock服务器场景
	callbackURL := suite.mockServer.GetCallbackURL(taskID)
	suite.mockServer.SetupFailThenSuccess(taskID)
	suite.T().Logf("Setup callback URL: %s", callbackURL)

	// 3. 通过API创建任务
	task := &CreateTaskRequest{
		CallbackURL:    callbackURL,
		Payload:        `{"test": "retry_data", "scenario": "fail_then_success"}`,
		RetryIntervals: []string{"1s", "2s", "4s", "8s", "16s"},
		Timeout:        "30s",
		Description:    "Test fail then success callback",
	}

	createdTask, err := suite.apiClient.CreateTask(task)
	suite.Require().NoError(err, "Failed to create task")
	suite.Equal(model.TaskStatusPending, createdTask.Status)
	suite.T().Logf("Task created: %s, status: %s", createdTask.ID, createdTask.Status)

	// 4. 等待系统自然处理任务（需要更长时间因为有重试）
	finalTask := suite.waitForTaskCompletion(taskID, 60*time.Second)
	suite.Require().NotNil(finalTask, "Task should eventually be completed")

	// 5. 验证最终成功
	suite.Equal(model.TaskStatusCompleted, finalTask.Status)
	suite.NotNil(finalTask.CompletedAt)
	suite.Equal(2, finalTask.RetryCount, "Should have 2 retries before success")
	suite.T().Logf("Task completed after retries: %s, retry_count: %d", finalTask.ID, finalTask.RetryCount)

	// 6. 验证回调历史 - 应该有3次调用
	callHistory := suite.mockServer.GetCallHistory(taskID)
	suite.Require().Len(callHistory, 3, "Should have exactly 3 callbacks")

	// 验证每次调用的响应
	suite.Equal(500, callHistory[0].Response.StatusCode, "First call should fail with 500")
	suite.Equal(502, callHistory[1].Response.StatusCode, "Second call should fail with 502")
	suite.Equal(200, callHistory[2].Response.StatusCode, "Third call should succeed with 200")

	// 7. 验证重试间隔
	suite.assertRetryIntervals(callHistory)

	// 8. 验证载荷一致性
	for _, record := range callHistory {
		suite.Contains(record.Body, "retry_data")
		suite.Contains(record.Body, "fail_then_success")
	}

	suite.T().Log("Fail then success callback test completed successfully")
}

// TestTimeoutThenSuccessCallback 测试超时后成功场景
func (suite *RealEndToEndTestSuite) TestTimeoutThenSuccessCallback() {
	suite.T().Log("=== Testing Timeout Then Success Callback ===")

	// 1. 生成唯一的任务ID
	taskID := "test_timeout_then_success_" + uuid.New().String()[:8]

	// 2. 设置Mock服务器场景
	callbackURL := suite.mockServer.GetCallbackURL(taskID)
	suite.mockServer.SetupTimeoutThenSuccess(taskID)
	suite.T().Logf("Setup callback URL: %s", callbackURL)

	// 3. 通过API创建任务
	task := &CreateTaskRequest{
		CallbackURL:    callbackURL,
		Payload:        `{"test": "timeout_data", "scenario": "timeout_then_success"}`,
		RetryIntervals: []string{"1s", "2s", "4s", "8s", "16s"},
		Timeout:        "5s", // 短超时时间用于测试
		Description:    "Test timeout then success callback",
	}

	createdTask, err := suite.apiClient.CreateTask(task)
	suite.Require().NoError(err, "Failed to create task")
	suite.T().Logf("Task created: %s, status: %s", createdTask.ID, createdTask.Status)

	// 4. 等待系统自然处理任务（需要更长时间因为有超时和重试）
	finalTask := suite.waitForTaskCompletion(taskID, 90*time.Second)
	suite.Require().NotNil(finalTask, "Task should eventually be completed")

	// 5. 验证最终成功
	suite.Equal(model.TaskStatusCompleted, finalTask.Status)
	suite.NotNil(finalTask.CompletedAt)
	suite.True(finalTask.RetryCount >= 2, "Should have at least 2 retries")
	suite.T().Logf("Task completed after timeout and retries: %s, retry_count: %d", finalTask.ID, finalTask.RetryCount)

	// 6. 验证回调历史
	callHistory := suite.mockServer.GetCallHistory(taskID)
	suite.True(len(callHistory) >= 3, "Should have at least 3 callback attempts")

	// 最后一次调用应该成功
	lastCall := callHistory[len(callHistory)-1]
	suite.Equal(200, lastCall.Response.StatusCode, "Last call should succeed")

	suite.T().Log("Timeout then success callback test completed successfully")
}

// TestEventualFailureCallback 测试最终失败场景
func (suite *RealEndToEndTestSuite) TestEventualFailureCallback() {
	suite.T().Log("=== Testing Eventual Failure Callback ===")

	// 1. 生成唯一的任务ID
	taskID := "test_eventual_failure_" + uuid.New().String()[:8]

	// 2. 设置Mock服务器场景
	callbackURL := suite.mockServer.GetCallbackURL(taskID)
	suite.mockServer.SetupEventualFailure(taskID)
	suite.T().Logf("Setup callback URL: %s", callbackURL)

	// 3. 通过API创建任务
	task := &CreateTaskRequest{
		CallbackURL:    callbackURL,
		Payload:        `{"test": "failure_data", "scenario": "eventual_failure"}`,
		RetryIntervals: []string{"1s", "2s", "4s"}, // 限制重试次数，确保最终失败
		Timeout:        "30s",
		Description:    "Test eventual failure callback",
	}

	createdTask, err := suite.apiClient.CreateTask(task)
	suite.Require().NoError(err, "Failed to create task")
	suite.T().Logf("Task created: %s, status: %s", createdTask.ID, createdTask.Status)

	// 4. 等待系统自然处理任务
	finalTask := suite.waitForTaskFailure(taskID, 60*time.Second)
	suite.Require().NotNil(finalTask, "Task should eventually fail")

	// 5. 验证最终失败
	suite.Equal(model.TaskStatusFailed, finalTask.Status)
	suite.Equal(3, finalTask.RetryCount, "Should have exhausted all retries")
	suite.NotEmpty(finalTask.LastError, "Should have error message")
	suite.T().Logf("Task failed as expected: %s, retry_count: %d, error: %s",
		finalTask.ID, finalTask.RetryCount, finalTask.LastError)

	// 6. 验证回调历史
	callHistory := suite.mockServer.GetCallHistory(taskID)
	suite.Equal(4, len(callHistory), "Should have 4 callback attempts (initial + 3 retries)")

	// 所有调用都应该失败
	for i, record := range callHistory {
		suite.True(record.Response.StatusCode >= 500,
			fmt.Sprintf("Call %d should fail with 5xx status", i+1))
	}

	suite.T().Log("Eventual failure callback test completed successfully")
}

// waitForTaskCompletion 等待任务完成
func (suite *RealEndToEndTestSuite) waitForTaskCompletion(taskID string, timeout time.Duration) *TaskResponse {
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		task, err := suite.apiClient.GetTask(taskID)
		if err != nil {
			suite.T().Logf("Error getting task %s: %v", taskID, err)
			time.Sleep(1 * time.Second)
			continue
		}

		suite.T().Logf("Task %s status: %s, retry_count: %d", taskID, task.Status, task.RetryCount)

		if task.Status == model.TaskStatusCompleted {
			return task
		}

		if task.Status == model.TaskStatusFailed || task.Status == model.TaskStatusCancelled {
			suite.T().Logf("Task %s ended with status: %s", taskID, task.Status)
			return task
		}

		time.Sleep(2 * time.Second)
	}

	suite.T().Logf("Timeout waiting for task %s completion", taskID)
	return nil
}

// waitForTaskFailure 等待任务失败
func (suite *RealEndToEndTestSuite) waitForTaskFailure(taskID string, timeout time.Duration) *TaskResponse {
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		task, err := suite.apiClient.GetTask(taskID)
		if err != nil {
			suite.T().Logf("Error getting task %s: %v", taskID, err)
			time.Sleep(1 * time.Second)
			continue
		}

		suite.T().Logf("Task %s status: %s, retry_count: %d", taskID, task.Status, task.RetryCount)

		if task.Status == model.TaskStatusFailed {
			return task
		}

		if task.Status == model.TaskStatusCompleted || task.Status == model.TaskStatusCancelled {
			suite.T().Logf("Task %s ended with unexpected status: %s", taskID, task.Status)
			return task
		}

		time.Sleep(2 * time.Second)
	}

	suite.T().Logf("Timeout waiting for task %s failure", taskID)
	return nil
}

// assertRetryIntervals 验证重试间隔
func (suite *RealEndToEndTestSuite) assertRetryIntervals(callHistory []CallbackRecord) {
	if len(callHistory) < 2 {
		return
	}

	for i := 1; i < len(callHistory); i++ {
		interval := callHistory[i].Timestamp.Sub(callHistory[i-1].Timestamp)
		// 重试间隔应该至少有1秒（配置中设置的最小间隔）
		suite.True(interval >= 1*time.Second,
			fmt.Sprintf("Retry interval %v should be >= 1s between call %d and %d",
				interval, i, i+1))
		suite.T().Logf("Retry interval between call %d and %d: %v", i, i+1, interval)
	}
}

// assertLogContains 验证日志包含指定内容
func (suite *RealEndToEndTestSuite) assertLogContains(logs []LogEntry, message string) {
	for _, log := range logs {
		if strings.Contains(log.Message, message) {
			return
		}
	}
	suite.Fail(fmt.Sprintf("Expected log message '%s' not found", message))
}

// assertLogNotContains 验证日志不包含指定内容
func (suite *RealEndToEndTestSuite) assertLogNotContains(logs []LogEntry, message string) {
	for _, log := range logs {
		if strings.Contains(log.Message, message) {
			suite.Fail(fmt.Sprintf("Unexpected log message '%s' found", message))
		}
	}
}

// TestTaskCancellation 测试任务取消场景
func (suite *RealEndToEndTestSuite) TestTaskCancellation() {
	suite.T().Log("=== Testing Task Cancellation ===")

	// 1. 生成唯一的任务ID
	taskID := "test_cancellation_" + uuid.New().String()[:8]

	// 2. 设置Mock服务器场景（永远不会被调用）
	callbackURL := suite.mockServer.GetCallbackURL(taskID)
	suite.T().Logf("Setup callback URL: %s", callbackURL)

	// 3. 通过API创建任务
	task := &CreateTaskRequest{
		CallbackURL:    callbackURL,
		Payload:        `{"test": "cancel_data", "scenario": "cancellation"}`,
		RetryIntervals: []string{"1s", "2s", "4s"},
		Timeout:        "30s",
		Description:    "Test task cancellation",
	}

	createdTask, err := suite.apiClient.CreateTask(task)
	suite.Require().NoError(err, "Failed to create task")
	suite.Equal(model.TaskStatusPending, createdTask.Status)
	suite.T().Logf("Task created: %s, status: %s", createdTask.ID, createdTask.Status)

	// 4. 立即取消任务
	err = suite.apiClient.CancelTask(taskID)
	suite.Require().NoError(err, "Failed to cancel task")
	suite.T().Logf("Task cancellation requested: %s", taskID)

	// 5. 等待任务状态更新为已取消
	cancelledTask := suite.waitForTaskCancellation(taskID, 30*time.Second)
	suite.Require().NotNil(cancelledTask, "Task should be cancelled")

	// 6. 验证最终状态
	suite.Equal(model.TaskStatusCancelled, cancelledTask.Status)
	suite.T().Logf("Task cancelled: %s, status: %s", cancelledTask.ID, cancelledTask.Status)

	// 7. 验证没有回调被执行
	callHistory := suite.mockServer.GetCallHistory(taskID)
	suite.Len(callHistory, 0, "No callbacks should be executed for cancelled task")

	suite.T().Log("Task cancellation test completed successfully")
}

// TestConcurrentTasks 测试并发任务处理
func (suite *RealEndToEndTestSuite) TestConcurrentTasks() {
	suite.T().Log("=== Testing Concurrent Tasks ===")

	const numTasks = 5
	taskIDs := make([]string, numTasks)

	// 1. 创建多个任务
	for i := 0; i < numTasks; i++ {
		taskID := fmt.Sprintf("test_concurrent_%d_%s", i, uuid.New().String()[:8])
		taskIDs[i] = taskID

		// 设置Mock服务器场景
		callbackURL := suite.mockServer.GetCallbackURL(taskID)
		suite.mockServer.SetupSuccessOnFirstTry(taskID)

		// 创建任务
		task := &CreateTaskRequest{
			CallbackURL:    callbackURL,
			Payload:        fmt.Sprintf(`{"test": "concurrent_data", "task_index": %d}`, i),
			RetryIntervals: []string{"1s", "2s", "4s"},
			Timeout:        "30s",
			Description:    fmt.Sprintf("Concurrent test task %d", i),
		}

		createdTask, err := suite.apiClient.CreateTask(task)
		suite.Require().NoError(err, "Failed to create task %d", i)
		suite.T().Logf("Task %d created: %s", i, createdTask.ID)
	}

	// 2. 等待所有任务完成
	completedTasks := make([]*TaskResponse, 0, numTasks)
	for _, taskID := range taskIDs {
		finalTask := suite.waitForTaskCompletion(taskID, 60*time.Second)
		suite.Require().NotNil(finalTask, "Task %s should be completed", taskID)
		completedTasks = append(completedTasks, finalTask)
	}

	// 3. 验证所有任务都成功完成
	for i, task := range completedTasks {
		suite.Equal(model.TaskStatusCompleted, task.Status, "Task %d should be completed", i)
		suite.Equal(0, task.RetryCount, "Task %d should have no retries", i)
		suite.T().Logf("Task %d completed: %s", i, task.ID)
	}

	// 4. 验证所有回调都被执行
	totalCallbacks := 0
	for _, taskID := range taskIDs {
		callHistory := suite.mockServer.GetCallHistory(taskID)
		suite.Len(callHistory, 1, "Task %s should have exactly one callback", taskID)
		totalCallbacks += len(callHistory)
	}
	suite.Equal(numTasks, totalCallbacks, "Total callbacks should equal number of tasks")

	suite.T().Log("Concurrent tasks test completed successfully")
}

// TestBusinessIDGrouping 测试业务ID分组
func (suite *RealEndToEndTestSuite) TestBusinessIDGrouping() {
	suite.T().Log("=== Testing Business ID Grouping ===")

	businessID1 := "business_group_001"
	businessID2 := "business_group_002"

	// 1. 为第一个业务ID创建任务
	taskIDs1 := make([]string, 3)
	for i := 0; i < 3; i++ {
		taskID := fmt.Sprintf("test_group1_%d_%s", i, uuid.New().String()[:8])
		taskIDs1[i] = taskID

		callbackURL := suite.mockServer.GetCallbackURL(taskID)
		suite.mockServer.SetupSuccessOnFirstTry(taskID)

		task := &CreateTaskRequest{
			CallbackURL:    callbackURL,
			Payload:        fmt.Sprintf(`{"business": "group1", "index": %d}`, i),
			RetryIntervals: []string{"1s", "2s", "4s"},
			Timeout:        "30s",
			Description:    fmt.Sprintf("Business group 1 task %d", i),
		}

		_, err := suite.apiClient.CreateTask(task)
		suite.Require().NoError(err, "Failed to create task for business 1")
	}

	// 2. 为第二个业务ID创建任务
	taskIDs2 := make([]string, 2)
	for i := 0; i < 2; i++ {
		taskID := fmt.Sprintf("test_group2_%d_%s", i, uuid.New().String()[:8])
		taskIDs2[i] = taskID

		callbackURL := suite.mockServer.GetCallbackURL(taskID)
		suite.mockServer.SetupSuccessOnFirstTry(taskID)

		task := &CreateTaskRequest{
			CallbackURL:    callbackURL,
			Payload:        fmt.Sprintf(`{"business": "group2", "index": %d}`, i),
			RetryIntervals: []string{"1s", "2s", "4s"},
			Timeout:        "30s",
			Description:    fmt.Sprintf("Business group 2 task %d", i),
		}

		_, err := suite.apiClient.CreateTask(task)
		suite.Require().NoError(err, "Failed to create task for business 2")
	}

	// 3. 等待所有任务完成
	allTaskIDs := append(taskIDs1, taskIDs2...)
	for _, taskID := range allTaskIDs {
		finalTask := suite.waitForTaskCompletion(taskID, 60*time.Second)
		suite.Require().NotNil(finalTask, "Task %s should be completed", taskID)
		suite.Equal(model.TaskStatusCompleted, finalTask.Status)
	}

	// 4. 验证可以按业务ID查询任务
	taskList1, err := suite.apiClient.ListTasks(businessID1, "", 1, 10)
	suite.Require().NoError(err, "Failed to list tasks for business 1")
	suite.Equal(3, len(taskList1.Tasks), "Should have 3 tasks for business 1")

	taskList2, err := suite.apiClient.ListTasks(businessID2, "", 1, 10)
	suite.Require().NoError(err, "Failed to list tasks for business 2")
	suite.Equal(2, len(taskList2.Tasks), "Should have 2 tasks for business 2")

	// 5. 验证任务属于正确的业务ID
	for _, task := range taskList1.Tasks {
		suite.Equal(businessID1, task.BusinessID, "Task should belong to business 1")
	}
	for _, task := range taskList2.Tasks {
		suite.Equal(businessID2, task.BusinessID, "Task should belong to business 2")
	}

	suite.T().Log("Business ID grouping test completed successfully")
}

// waitForTaskCancellation 等待任务取消
func (suite *RealEndToEndTestSuite) waitForTaskCancellation(taskID string, timeout time.Duration) *TaskResponse {
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		task, err := suite.apiClient.GetTask(taskID)
		if err != nil {
			suite.T().Logf("Error getting task %s: %v", taskID, err)
			time.Sleep(1 * time.Second)
			continue
		}

		suite.T().Logf("Task %s status: %s", taskID, task.Status)

		if task.Status == model.TaskStatusCancelled {
			return task
		}

		time.Sleep(1 * time.Second)
	}

	suite.T().Logf("Timeout waiting for task %s cancellation", taskID)
	return nil
}

// TestRealEndToEndIntegration 运行所有真实端到端测试
func TestRealEndToEndIntegration(t *testing.T) {
	suite.Run(t, new(RealEndToEndTestSuite))
}
