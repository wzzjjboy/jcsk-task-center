package integration

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"task-center/internal/config"
	"task-center/internal/database"
	"task-center/internal/model"
	"task-center/internal/repository"
)

// DatabaseIntegrationTestSuite 数据库集成测试套件
type DatabaseIntegrationTestSuite struct {
	suite.Suite
	mysql    *database.MySQLConnection
	taskRepo repository.TaskRepository
	logRepo  repository.ExecutionLogRepository
	ctx      context.Context
}

// SetupSuite 测试套件初始化
func (suite *DatabaseIntegrationTestSuite) SetupSuite() {
	// 只在集成测试环境中运行
	if testing.Short() {
		suite.T().Skip("跳过数据库集成测试")
	}

	suite.ctx = context.Background()

	// 初始化数据库连接
	dbConfig := config.DatabaseConfig{
		Driver:          "mysql",
		DSN:             "root:root123@tcp(localhost:3306)/callback_task_system_test?charset=utf8mb4&parseTime=True&loc=Local",
		MaxOpenConns:    10,
		MaxIdleConns:    5,
		ConnMaxLifetime: 3600 * time.Second,
		ConnMaxIdleTime: 600 * time.Second,
	}

	mysql, err := database.NewMySQLConnection(dbConfig)
	suite.Require().NoError(err, "Failed to connect to MySQL")
	suite.mysql = mysql

	// 初始化仓储层
	suite.taskRepo = repository.NewTaskRepository(mysql.GetDB())
	suite.logRepo = repository.NewExecutionLogRepository(mysql.GetDB())

	// 清理测试数据
	suite.cleanupTestData()
}

// TearDownSuite 测试套件清理
func (suite *DatabaseIntegrationTestSuite) TearDownSuite() {
	if suite.mysql != nil {
		suite.cleanupTestData()
		suite.mysql.Close()
	}
}

// SetupTest 每个测试前的准备
func (suite *DatabaseIntegrationTestSuite) SetupTest() {
	suite.cleanupTestData()
}

// TearDownTest 每个测试后的清理
func (suite *DatabaseIntegrationTestSuite) TearDownTest() {
	suite.cleanupTestData()
}

// cleanupTestData 清理测试数据
func (suite *DatabaseIntegrationTestSuite) cleanupTestData() {
	db := suite.mysql.GetDB()

	// 删除测试数据（按依赖关系顺序）
	_, _ = db.Exec("DELETE FROM execution_logs WHERE task_id LIKE 'test_%'")
	_, _ = db.Exec("DELETE FROM task_metrics WHERE task_id LIKE 'test_%'")
	_, _ = db.Exec("DELETE FROM tasks WHERE id LIKE 'test_%'")
}

// TestDatabaseConnection 测试数据库连接
func (suite *DatabaseIntegrationTestSuite) TestDatabaseConnection() {
	suite.T().Log("=== Testing Database Connection ===")

	// 测试连接是否有效
	err := suite.mysql.GetDB().Ping()
	suite.NoError(err, "Database ping should succeed")

	// 测试连接池状态
	stats := suite.mysql.GetDB().Stats()
	suite.True(stats.MaxOpenConnections > 0, "Max open connections should be configured")
	suite.T().Logf("Database stats: Open=%d, InUse=%d, Idle=%d",
		stats.OpenConnections, stats.InUse, stats.Idle)
}

// TestTaskRepository 测试任务仓储层
func (suite *DatabaseIntegrationTestSuite) TestTaskRepository() {
	suite.T().Log("=== Testing Task Repository ===")

	// 创建测试任务
	task := &model.Task{
		ID:          "test_task_001",
		BusinessID:  "test_business",
		CallbackURL: "https://example.com/callback",
		HTTPMethod:  "POST",
		RequestHeaders: model.JSONMap{
			"Content-Type": "application/json",
		},
		Payload: model.NullableJSON{
			RawMessage: []byte(`{"test": "data"}`),
			Valid:      true,
		},
		Status:         model.TaskStatusPending,
		MaxRetries:     3,
		CurrentRetry:   0,
		Priority:       1,
		RetryIntervals: model.DurationSlice{time.Second, 2 * time.Second, 4 * time.Second},
		Timeout:        30000, // 毫秒
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// 测试创建任务
	err := suite.taskRepo.Create(suite.ctx, task)
	suite.NoError(err, "Create task should succeed")

	// 测试根据ID查询任务
	retrievedTask, err := suite.taskRepo.GetByID(suite.ctx, task.ID)
	suite.NoError(err, "Get task by ID should succeed")
	suite.NotNil(retrievedTask, "Retrieved task should not be nil")
	suite.Equal(task.ID, retrievedTask.ID)
	suite.Equal(task.BusinessID, retrievedTask.BusinessID)
	suite.Equal(task.CallbackURL, retrievedTask.CallbackURL)
	suite.Equal(task.Status, retrievedTask.Status)

	// 测试更新任务状态
	err = suite.taskRepo.UpdateStatus(suite.ctx, task.ID, model.TaskStatusRunning)
	suite.NoError(err, "Update task status should succeed")

	retrievedTask, err = suite.taskRepo.GetByID(suite.ctx, task.ID)
	suite.NoError(err, "Get updated task should succeed")
	suite.Equal(model.TaskStatusRunning, retrievedTask.Status)

	// 测试任务列表查询
	taskStatus := model.TaskStatusRunning
	tasks, total, err := suite.taskRepo.ListWithFilter(suite.ctx, &repository.TaskFilter{
		BusinessID: &task.BusinessID,
		Status:     &taskStatus,
		Page:       1,
		Size:       10,
	})
	suite.NoError(err, "List tasks should succeed")
	suite.Equal(int64(1), total, "Should have 1 task")
	suite.Len(tasks, 1, "Should return 1 task")

	// 测试删除任务
	err = suite.taskRepo.Delete(suite.ctx, task.ID)
	suite.NoError(err, "Delete task should succeed")

	_, err = suite.taskRepo.GetByID(suite.ctx, task.ID)
	suite.Error(err, "Get deleted task should fail")
}

// TestExecutionLogRepository 测试执行日志仓储层
func (suite *DatabaseIntegrationTestSuite) TestExecutionLogRepository() {
	suite.T().Log("=== Testing Execution Log Repository ===")

	// 首先创建一个任务
	task := &model.Task{
		ID:           "test_task_002",
		BusinessID:   "test_business",
		CallbackURL:  "https://example.com/callback",
		HTTPMethod:   "POST",
		Status:       model.TaskStatusPending,
		MaxRetries:   3,
		CurrentRetry: 0,
		Priority:     1,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	err := suite.taskRepo.Create(suite.ctx, task)
	suite.Require().NoError(err, "Create task should succeed")

	// 创建测试执行日志
	log := &model.ExecutionLog{
		ID:            "test_log_001",
		TaskID:        task.ID,
		ExecuteTime:   time.Now(),
		AttemptNumber: 1,
		RequestURL:    task.CallbackURL,
		RequestMethod: task.HTTPMethod,
		RequestBody:   "test request body",
		ResponseCode:  200,
		ResponseBody:  "test response body",
		IsSuccess:     true,
		Duration:      1500,
		CreatedAt:     time.Now(),
	}

	// 测试创建执行日志
	err = suite.logRepo.Create(suite.ctx, log)
	suite.NoError(err, "Create execution log should succeed")

	// 测试根据任务ID查询执行日志
	logs, err := suite.logRepo.GetByTaskID(suite.ctx, task.ID, 10, 0)
	suite.NoError(err, "Get logs by task ID should succeed")
	suite.Len(logs, 1, "Should have 1 log")
	suite.Equal(log.ID, logs[0].ID)
	suite.Equal(log.TaskID, logs[0].TaskID)
	suite.Equal(log.IsSuccess, logs[0].IsSuccess)

	// 测试分页查询执行日志
	pagedLogs, err := suite.logRepo.GetByTaskID(suite.ctx, task.ID, 10, 0)
	suite.NoError(err, "List logs should succeed")
	suite.Len(pagedLogs, 1, "Should return 1 log")
}

// TestDatabaseTransaction 测试数据库事务
func (suite *DatabaseIntegrationTestSuite) TestDatabaseTransaction() {
	suite.T().Log("=== Testing Database Transaction ===")

	// 创建两个测试任务
	task1 := &model.Task{
		ID:          "test_task_tx_001",
		BusinessID:  "test_business",
		CallbackURL: "https://example.com/callback1",
		HTTPMethod:  "POST",
		Status:      model.TaskStatusPending,
		MaxRetries:  3,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	task2 := &model.Task{
		ID:          "test_task_tx_002",
		BusinessID:  "test_business",
		CallbackURL: "https://example.com/callback2",
		HTTPMethod:  "POST",
		Status:      model.TaskStatusPending,
		MaxRetries:  3,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// 开始事务
	tx, err := suite.mysql.GetDB().Begin()
	suite.Require().NoError(err, "Begin transaction should succeed")

	// 在事务中创建任务
	_, err = tx.Exec(`
		INSERT INTO tasks (id, business_id, callback_url, http_method, status, max_retries, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, task1.ID, task1.BusinessID, task1.CallbackURL, task1.HTTPMethod,
		task1.Status, task1.MaxRetries, task1.CreatedAt, task1.UpdatedAt)
	suite.NoError(err, "Insert task1 in transaction should succeed")

	_, err = tx.Exec(`
		INSERT INTO tasks (id, business_id, callback_url, http_method, status, max_retries, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, task2.ID, task2.BusinessID, task2.CallbackURL, task2.HTTPMethod,
		task2.Status, task2.MaxRetries, task2.CreatedAt, task2.UpdatedAt)
	suite.NoError(err, "Insert task2 in transaction should succeed")

	// 提交事务
	err = tx.Commit()
	suite.NoError(err, "Commit transaction should succeed")

	// 验证任务已创建
	_, err = suite.taskRepo.GetByID(suite.ctx, task1.ID)
	suite.NoError(err, "Task1 should exist after commit")

	_, err = suite.taskRepo.GetByID(suite.ctx, task2.ID)
	suite.NoError(err, "Task2 should exist after commit")

	// 测试事务回滚
	task3 := &model.Task{
		ID:          "test_task_tx_003",
		BusinessID:  "test_business",
		CallbackURL: "https://example.com/callback3",
		HTTPMethod:  "POST",
		Status:      model.TaskStatusPending,
		MaxRetries:  3,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	tx2, err := suite.mysql.GetDB().Begin()
	suite.Require().NoError(err, "Begin second transaction should succeed")

	_, err = tx2.Exec(`
		INSERT INTO tasks (id, business_id, callback_url, http_method, status, max_retries, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, task3.ID, task3.BusinessID, task3.CallbackURL, task3.HTTPMethod,
		task3.Status, task3.MaxRetries, task3.CreatedAt, task3.UpdatedAt)
	suite.NoError(err, "Insert task3 in transaction should succeed")

	// 回滚事务
	err = tx2.Rollback()
	suite.NoError(err, "Rollback transaction should succeed")

	// 验证任务未创建
	_, err = suite.taskRepo.GetByID(suite.ctx, task3.ID)
	suite.Error(err, "Task3 should not exist after rollback")
}

// TestDatabaseConcurrency 测试数据库并发访问
func (suite *DatabaseIntegrationTestSuite) TestDatabaseConcurrency() {
	suite.T().Log("=== Testing Database Concurrency ===")

	const numGoroutines = 10
	const tasksPerGoroutine = 5

	// 并发创建任务
	errChan := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(goroutineID int) {
			for j := 0; j < tasksPerGoroutine; j++ {
				task := &model.Task{
					ID:           suite.T().Name() + "_concurrent_task_" + fmt.Sprintf("%d_%d", goroutineID, j),
					BusinessID:   "test_business",
					CallbackURL:  "https://example.com/callback",
					HTTPMethod:   "POST",
					Status:       model.TaskStatusPending,
					MaxRetries:   3,
					CurrentRetry: 0,
					Priority:     1,
					Timeout:      30000,
					CreatedAt:    time.Now(),
					UpdatedAt:    time.Now(),
				}

				err := suite.taskRepo.Create(suite.ctx, task)
				if err != nil {
					errChan <- err
					return
				}
			}
			errChan <- nil
		}(i)
	}

	// 等待所有goroutine完成
	for i := 0; i < numGoroutines; i++ {
		err := <-errChan
		suite.NoError(err, "Concurrent task creation should succeed")
	}

	defaultBusinessID := "test_business"
	tasks, total, err := suite.taskRepo.ListWithFilter(suite.ctx, &repository.TaskFilter{
		BusinessID: &defaultBusinessID,
		Page:       1,
		Size:       100,
	})
	suite.NoError(err, "List tasks should succeed")
	suite.Equal(int64(numGoroutines*tasksPerGoroutine), total,
		"Should have created %d tasks", numGoroutines*tasksPerGoroutine)
	suite.Len(tasks, numGoroutines*tasksPerGoroutine,
		"Should return %d tasks", numGoroutines*tasksPerGoroutine)
}

// TestDatabasePerformance 测试数据库性能
func (suite *DatabaseIntegrationTestSuite) TestDatabasePerformance() {
	suite.T().Log("=== Testing Database Performance ===")

	const numTasks = 100

	// 批量创建任务的性能测试
	start := time.Now()
	for i := 0; i < numTasks; i++ {
		task := &model.Task{
			ID:           suite.T().Name() + "_perf_task_" + fmt.Sprintf("%d", i),
			BusinessID:   "test_business",
			CallbackURL:  "https://example.com/callback",
			HTTPMethod:   "POST",
			Status:       model.TaskStatusPending,
			MaxRetries:   3,
			CurrentRetry: 0,
			Priority:     1,
			Timeout:      30000,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		err := suite.taskRepo.Create(suite.ctx, task)
		suite.Require().NoError(err, "Create task should succeed")
	}
	createDuration := time.Since(start)

	suite.T().Logf("Created %d tasks in %v (%.2f tasks/sec)",
		numTasks, createDuration, float64(numTasks)/createDuration.Seconds())

	// 查询性能测试
	start = time.Now()
	for i := 0; i < 10; i++ {
		defaultBusinessID := "test_business"
		_, _, err := suite.taskRepo.ListWithFilter(suite.ctx, &repository.TaskFilter{
			BusinessID: &defaultBusinessID,
			Page:       1,
			Size:       50,
		})
		suite.Require().NoError(err, "List tasks should succeed")
	}
	queryDuration := time.Since(start)

	suite.T().Logf("Executed 10 list queries in %v (%.2f queries/sec)",
		queryDuration, float64(10)/queryDuration.Seconds())

	// 验证性能基准
	avgCreateTime := createDuration / time.Duration(numTasks)
	avgQueryTime := queryDuration / 10

	suite.T().Logf("Average create time: %v", avgCreateTime)
	suite.T().Logf("Average query time: %v", avgQueryTime)

	// 性能断言（这些值可能需要根据实际环境调整）
	suite.Less(avgCreateTime, 10*time.Millisecond, "Create should be fast")
	suite.Less(avgQueryTime, 50*time.Millisecond, "Query should be fast")
}

// TestDatabaseIntegration 运行数据库集成测试
func TestDatabaseIntegration(t *testing.T) {
	suite.Run(t, new(DatabaseIntegrationTestSuite))
}
