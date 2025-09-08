package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"task-center/internal/config"
	"task-center/internal/database"
	"task-center/internal/model"
	"task-center/internal/repository"
)

// DatabaseRedisIntegrationTestSuite 数据库和Redis协同集成测试套件
type DatabaseRedisIntegrationTestSuite struct {
	suite.Suite
	mysql    *database.MySQLConnection
	redis    *database.RedisConnection
	taskRepo repository.TaskRepository
	logRepo  repository.ExecutionLogRepository
	ctx      context.Context
}

// SetupSuite 测试套件初始化
func (suite *DatabaseRedisIntegrationTestSuite) SetupSuite() {
	// 只在集成测试环境中运行
	if testing.Short() {
		suite.T().Skip("跳过数据库和Redis协同集成测试")
	}

	suite.ctx = context.Background()

	// 初始化MySQL连接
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

	// 初始化Redis连接
	redisConfig := config.RedisConfig{
		Addr:         "localhost:6379",
		Password:     "",
		DB:           15, // 使用独立的测试数据库
		PoolSize:     5,
		MinIdleConns: 2,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	}

	redis, err := database.NewRedisConnection(redisConfig)
	suite.Require().NoError(err, "Failed to connect to Redis")
	suite.redis = redis

	// 初始化仓储层
	suite.taskRepo = repository.NewTaskRepository(mysql.GetDB())
	suite.logRepo = repository.NewExecutionLogRepository(mysql.GetDB())

	// 清理测试数据
	suite.cleanupTestData()
}

// TearDownSuite 测试套件清理
func (suite *DatabaseRedisIntegrationTestSuite) TearDownSuite() {
	if suite.mysql != nil || suite.redis != nil {
		suite.cleanupTestData()
	}

	if suite.mysql != nil {
		suite.mysql.Close()
	}

	if suite.redis != nil {
		suite.redis.Close()
	}
}

// SetupTest 每个测试前的准备
func (suite *DatabaseRedisIntegrationTestSuite) SetupTest() {
	suite.cleanupTestData()
}

// TearDownTest 每个测试后的清理
func (suite *DatabaseRedisIntegrationTestSuite) TearDownTest() {
	suite.cleanupTestData()
}

// cleanupTestData 清理测试数据
func (suite *DatabaseRedisIntegrationTestSuite) cleanupTestData() {
	// 清理数据库
	if suite.mysql != nil {
		db := suite.mysql.GetDB()
		_, _ = db.Exec("DELETE FROM execution_logs WHERE task_id LIKE 'test_%'")
		_, _ = db.Exec("DELETE FROM task_metrics WHERE task_id LIKE 'test_%'")
		_, _ = db.Exec("DELETE FROM tasks WHERE id LIKE 'test_%'")
	}

	// 清理Redis
	if suite.redis != nil {
		client := suite.redis.GetClient()
		keys, err := client.Keys(suite.ctx, "test_*").Result()
		if err == nil && len(keys) > 0 {
			client.Del(suite.ctx, keys...)
		}
	}
}

// TestTaskPersistenceAndCaching 测试任务持久化和缓存
func (suite *DatabaseRedisIntegrationTestSuite) TestTaskPersistenceAndCaching() {
	suite.T().Log("=== Testing Task Persistence and Caching ===")

	// 1. 创建任务并保存到数据库
	task := &model.Task{
		ID:          "test_cached_task_001",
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

	err := suite.taskRepo.Create(suite.ctx, task)
	suite.Require().NoError(err, "Create task in database should succeed")

	// 2. 将任务缓存到Redis
	taskData, err := json.Marshal(task)
	suite.Require().NoError(err, "Task serialization should succeed")

	cacheKey := fmt.Sprintf("task:cache:%s", task.ID)
	client := suite.redis.GetClient()
	err = client.Set(suite.ctx, cacheKey, taskData, 5*time.Minute).Err()
	suite.NoError(err, "Cache task should succeed")

	// 3. 从缓存读取任务（模拟快速访问）
	cachedData, err := client.Get(suite.ctx, cacheKey).Result()
	suite.NoError(err, "Get cached task should succeed")

	var cachedTask model.Task
	err = json.Unmarshal([]byte(cachedData), &cachedTask)
	suite.NoError(err, "Task deserialization should succeed")

	suite.Equal(task.ID, cachedTask.ID)
	suite.Equal(task.BusinessID, cachedTask.BusinessID)

	// 4. 更新数据库中的任务状态
	err = suite.taskRepo.UpdateStatus(suite.ctx, task.ID, model.TaskStatusRunning)
	suite.NoError(err, "Update task status should succeed")

	// 5. 更新Redis缓存
	cachedTask.Status = model.TaskStatusRunning
	cachedTask.UpdatedAt = time.Now()

	updatedData, err := json.Marshal(cachedTask)
	suite.Require().NoError(err, "Updated task serialization should succeed")

	err = client.Set(suite.ctx, cacheKey, updatedData, 5*time.Minute).Err()
	suite.NoError(err, "Update cache should succeed")

	// 6. 验证数据库和缓存的一致性
	dbTask, err := suite.taskRepo.GetByID(suite.ctx, task.ID)
	suite.NoError(err, "Get task from database should succeed")

	finalCachedData, err := client.Get(suite.ctx, cacheKey).Result()
	suite.NoError(err, "Get final cached task should succeed")

	var finalCachedTask model.Task
	err = json.Unmarshal([]byte(finalCachedData), &finalCachedTask)
	suite.NoError(err, "Final task deserialization should succeed")

	suite.Equal(dbTask.Status, finalCachedTask.Status, "Database and cache should be consistent")
	suite.Equal(model.TaskStatusRunning, dbTask.Status)
	suite.Equal(model.TaskStatusRunning, finalCachedTask.Status)
}

// TestSessionManagement 测试会话管理
func (suite *DatabaseRedisIntegrationTestSuite) TestSessionManagement() {
	suite.T().Log("=== Testing Session Management ===")

	client := suite.redis.GetClient()

	// 模拟用户会话
	sessionID := "test_session_001"
	userID := "test_user_001"
	sessionData := map[string]interface{}{
		"user_id":       userID,
		"login_time":    time.Now().Unix(),
		"permissions":   []string{"read", "write", "admin"},
		"last_activity": time.Now().Unix(),
	}

	// 1. 创建会话
	sessionKey := fmt.Sprintf("session:%s", sessionID)
	sessionDataJSON, err := json.Marshal(sessionData)
	suite.Require().NoError(err, "Session data serialization should succeed")

	err = client.Set(suite.ctx, sessionKey, sessionDataJSON, 30*time.Minute).Err()
	suite.NoError(err, "Create session should succeed")

	// 2. 同时在数据库中记录用户活动
	activityLog := &model.ExecutionLog{
		ID:            "test_activity_001",
		TaskID:        "session_activity",
		ExecuteTime:   time.Now(),
		AttemptNumber: 1,
		RequestURL:    "/api/v1/login",
		RequestMethod: "POST",
		RequestBody:   fmt.Sprintf(`{"user_id": "%s", "session_id": "%s"}`, userID, sessionID),
		ResponseCode:  200,
		ResponseBody:  "Login successful",
		IsSuccess:     true,
		Duration:      150,
		CreatedAt:     time.Now(),
	}

	err = suite.logRepo.Create(suite.ctx, activityLog)
	suite.NoError(err, "Create activity log should succeed")

	// 3. 验证会话存在
	retrievedData, err := client.Get(suite.ctx, sessionKey).Result()
	suite.NoError(err, "Get session should succeed")

	var retrievedSession map[string]interface{}
	err = json.Unmarshal([]byte(retrievedData), &retrievedSession)
	suite.NoError(err, "Session data deserialization should succeed")

	suite.Equal(userID, retrievedSession["user_id"])

	// 4. 更新会话最后活动时间
	sessionData["last_activity"] = time.Now().Unix()
	updatedSessionData, err := json.Marshal(sessionData)
	suite.Require().NoError(err, "Updated session data serialization should succeed")

	err = client.Set(suite.ctx, sessionKey, updatedSessionData, 30*time.Minute).Err()
	suite.NoError(err, "Update session should succeed")

	// 5. 查询用户的所有活动日志
	logs, err := suite.logRepo.GetByTaskID(suite.ctx, "session_activity", 10, 0)
	suite.NoError(err, "Get activity logs should succeed")
	suite.Len(logs, 1, "Should have 1 activity log")
	suite.Equal(activityLog.ID, logs[0].ID)
}

// TestDistributedLockWithPersistence 测试分布式锁与持久化
func (suite *DatabaseRedisIntegrationTestSuite) TestDistributedLockWithPersistence() {
	suite.T().Log("=== Testing Distributed Lock with Persistence ===")

	client := suite.redis.GetClient()

	lockKey := "test_distributed_lock_001"
	processID := "test_process_001"
	lockTTL := 30 * time.Second

	// 1. 获取分布式锁
	success, err := client.SetNX(suite.ctx, lockKey, processID, lockTTL).Result()
	suite.NoError(err, "Acquire lock should succeed")
	suite.True(success, "Should successfully acquire lock")

	// 2. 在持有锁的情况下执行数据库操作
	task := &model.Task{
		ID:           "test_locked_task_001",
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

	err = suite.taskRepo.Create(suite.ctx, task)
	suite.NoError(err, "Create task while holding lock should succeed")

	// 3. 在Redis中记录锁的使用情况
	lockInfoKey := fmt.Sprintf("lock:info:%s", lockKey)
	lockInfo := map[string]interface{}{
		"process_id":  processID,
		"acquired_at": time.Now().Unix(),
		"operation":   "task_creation",
		"task_id":     task.ID,
	}

	lockInfoData, err := json.Marshal(lockInfo)
	suite.Require().NoError(err, "Lock info serialization should succeed")

	err = client.Set(suite.ctx, lockInfoKey, lockInfoData, lockTTL).Err()
	suite.NoError(err, "Store lock info should succeed")

	// 4. 模拟另一个进程尝试获取锁（应该失败）
	anotherProcessID := "test_process_002"
	success2, err := client.SetNX(suite.ctx, lockKey, anotherProcessID, lockTTL).Result()
	suite.NoError(err, "Second lock attempt should succeed")
	suite.False(success2, "Should fail to acquire existing lock")

	// 5. 完成操作并释放锁
	err = suite.taskRepo.UpdateStatus(suite.ctx, task.ID, model.TaskStatusRunning)
	suite.NoError(err, "Update task status should succeed")

	// 使用Lua脚本原子性释放锁
	luaScript := `
		if redis.call("get", KEYS[1]) == ARGV[1] then
			redis.call("del", KEYS[1])
			redis.call("del", KEYS[2])
			return 1
		else
			return 0
		end
	`

	result, err := client.Eval(suite.ctx, luaScript, []string{lockKey, lockInfoKey}, processID).Result()
	suite.NoError(err, "Release lock should succeed")
	suite.Equal(int64(1), result, "Lock should be successfully released")

	// 6. 验证锁已释放，另一个进程现在可以获取锁
	success3, err := client.SetNX(suite.ctx, lockKey, anotherProcessID, lockTTL).Result()
	suite.NoError(err, "Third lock attempt should succeed")
	suite.True(success3, "Should successfully acquire released lock")

	// 清理
	client.Del(suite.ctx, lockKey)
}

// TestTransactionalConsistency 测试事务一致性
func (suite *DatabaseRedisIntegrationTestSuite) TestTransactionalConsistency() {
	suite.T().Log("=== Testing Transactional Consistency ===")

	client := suite.redis.GetClient()

	// 1. 开始数据库事务
	tx, err := suite.mysql.GetDB().Begin()
	suite.Require().NoError(err, "Begin database transaction should succeed")

	// 2. 在事务中创建任务
	task := &model.Task{
		ID:           "test_tx_task_001",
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

	_, err = tx.Exec(`
		INSERT INTO tasks (id, business_id, callback_url, http_method, status, max_retries, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, task.ID, task.BusinessID, task.CallbackURL, task.HTTPMethod,
		task.Status, task.MaxRetries, task.CreatedAt, task.UpdatedAt)
	suite.NoError(err, "Insert task in transaction should succeed")

	// 3. 同时在Redis中预置缓存（模拟乐观缓存）
	cacheKey := fmt.Sprintf("task:cache:%s", task.ID)
	taskData, err := json.Marshal(task)
	suite.Require().NoError(err, "Task serialization should succeed")

	err = client.Set(suite.ctx, cacheKey, taskData, 5*time.Minute).Err()
	suite.NoError(err, "Set cache before commit should succeed")

	// 4. 提交数据库事务
	err = tx.Commit()
	suite.NoError(err, "Commit transaction should succeed")

	// 5. 验证数据库和缓存的一致性
	dbTask, err := suite.taskRepo.GetByID(suite.ctx, task.ID)
	suite.NoError(err, "Get task from database should succeed")

	cachedData, err := client.Get(suite.ctx, cacheKey).Result()
	suite.NoError(err, "Get cached task should succeed")

	var cachedTask model.Task
	err = json.Unmarshal([]byte(cachedData), &cachedTask)
	suite.NoError(err, "Task deserialization should succeed")

	suite.Equal(dbTask.ID, cachedTask.ID)
	suite.Equal(dbTask.Status, cachedTask.Status)

	// 6. 测试回滚场景
	task2 := &model.Task{
		ID:          "test_tx_task_002",
		BusinessID:  "test_business",
		CallbackURL: "https://example.com/callback",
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
	`, task2.ID, task2.BusinessID, task2.CallbackURL, task2.HTTPMethod,
		task2.Status, task2.MaxRetries, task2.CreatedAt, task2.UpdatedAt)
	suite.NoError(err, "Insert second task in transaction should succeed")

	// 设置缓存
	cacheKey2 := fmt.Sprintf("task:cache:%s", task2.ID)
	task2Data, err := json.Marshal(task2)
	suite.Require().NoError(err, "Task2 serialization should succeed")

	err = client.Set(suite.ctx, cacheKey2, task2Data, 5*time.Minute).Err()
	suite.NoError(err, "Set cache for task2 should succeed")

	// 回滚事务
	err = tx2.Rollback()
	suite.NoError(err, "Rollback transaction should succeed")

	// 清理对应的缓存（模拟事务回滚后的缓存清理）
	client.Del(suite.ctx, cacheKey2)

	// 验证任务2不存在于数据库
	_, err = suite.taskRepo.GetByID(suite.ctx, task2.ID)
	suite.Error(err, "Task2 should not exist after rollback")

	// 验证缓存也已清理
	_, err = client.Get(suite.ctx, cacheKey2).Result()
	suite.Error(err, "Task2 cache should not exist after cleanup")
}

// TestPerformanceComparison 测试性能对比
func (suite *DatabaseRedisIntegrationTestSuite) TestPerformanceComparison() {
	suite.T().Log("=== Testing Performance Comparison ===")

	client := suite.redis.GetClient()

	// 创建测试任务
	task := &model.Task{
		ID:          "test_perf_task_001",
		BusinessID:  "test_business",
		CallbackURL: "https://example.com/callback",
		HTTPMethod:  "POST",
		Status:      model.TaskStatusPending,
		MaxRetries:  3,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := suite.taskRepo.Create(suite.ctx, task)
	suite.Require().NoError(err, "Create task should succeed")

	// 缓存任务
	cacheKey := fmt.Sprintf("task:cache:%s", task.ID)
	taskData, err := json.Marshal(task)
	suite.Require().NoError(err, "Task serialization should succeed")

	err = client.Set(suite.ctx, cacheKey, taskData, 5*time.Minute).Err()
	suite.NoError(err, "Cache task should succeed")

	const numReads = 100

	// 测试从数据库读取的性能
	start := time.Now()
	for i := 0; i < numReads; i++ {
		_, err := suite.taskRepo.GetByID(suite.ctx, task.ID)
		suite.Require().NoError(err, "Database read should succeed")
	}
	dbDuration := time.Since(start)

	// 测试从Redis读取的性能
	start = time.Now()
	for i := 0; i < numReads; i++ {
		_, err := client.Get(suite.ctx, cacheKey).Result()
		suite.Require().NoError(err, "Redis read should succeed")
	}
	redisDuration := time.Since(start)

	suite.T().Logf("Database %d reads took: %v (avg: %v)", numReads, dbDuration, dbDuration/numReads)
	suite.T().Logf("Redis %d reads took: %v (avg: %v)", numReads, redisDuration, redisDuration/numReads)

	speedup := float64(dbDuration) / float64(redisDuration)
	suite.T().Logf("Redis speedup: %.2fx", speedup)

	// Redis通常应该更快
	suite.True(redisDuration < dbDuration, "Redis should be faster than database")
}

// TestDatabaseRedisIntegration 运行数据库和Redis协同集成测试
func TestDatabaseRedisIntegration(t *testing.T) {
	suite.Run(t, new(DatabaseRedisIntegrationTestSuite))
}
