package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/suite"

	"task-center/internal/config"
	"task-center/internal/database"
	"task-center/internal/model"
)

// RedisIntegrationTestSuite Redis集成测试套件
type RedisIntegrationTestSuite struct {
	suite.Suite
	redisConn *database.RedisConnection
	ctx       context.Context
}

// SetupSuite 测试套件初始化
func (suite *RedisIntegrationTestSuite) SetupSuite() {
	// 只在集成测试环境中运行
	if testing.Short() {
		suite.T().Skip("跳过Redis集成测试")
	}

	suite.ctx = context.Background()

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

	redisConn, err := database.NewRedisConnection(redisConfig)
	suite.Require().NoError(err, "Failed to connect to Redis")
	suite.redisConn = redisConn

	// 清理测试数据
	suite.cleanupTestData()
}

// TearDownSuite 测试套件清理
func (suite *RedisIntegrationTestSuite) TearDownSuite() {
	if suite.redisConn != nil {
		suite.cleanupTestData()
		suite.redisConn.Close()
	}
}

// SetupTest 每个测试前的准备
func (suite *RedisIntegrationTestSuite) SetupTest() {
	suite.cleanupTestData()
}

// TearDownTest 每个测试后的清理
func (suite *RedisIntegrationTestSuite) TearDownTest() {
	suite.cleanupTestData()
}

// cleanupTestData 清理测试数据
func (suite *RedisIntegrationTestSuite) cleanupTestData() {
	client := suite.redisConn.GetClient()

	// 删除所有以test_开头的key
	keys, err := client.Keys(suite.ctx, "test_*").Result()
	if err == nil && len(keys) > 0 {
		client.Del(suite.ctx, keys...)
	}

	// 清空Asynq相关的测试队列
	testQueues := []string{
		"asynq:queues:test_queue",
		"asynq:pending:test_queue",
		"asynq:active:test_queue",
		"asynq:retry:test_queue",
		"asynq:archived:test_queue",
	}

	for _, queue := range testQueues {
		client.Del(suite.ctx, queue)
	}
}

// TestRedisConnection 测试Redis连接
func (suite *RedisIntegrationTestSuite) TestRedisConnection() {
	suite.T().Log("=== Testing Redis Connection ===")

	client := suite.redisConn.GetClient()

	// 测试连接是否有效
	pong, err := client.Ping(suite.ctx).Result()
	suite.NoError(err, "Redis ping should succeed")
	suite.Equal("PONG", pong, "Redis should respond with PONG")

	// 测试连接池信息
	poolStats := client.PoolStats()
	suite.T().Logf("Redis pool stats: Hits=%d, Misses=%d, Timeouts=%d, TotalConns=%d, IdleConns=%d",
		poolStats.Hits, poolStats.Misses, poolStats.Timeouts, poolStats.TotalConns, poolStats.IdleConns)

	suite.True(poolStats.TotalConns >= 0, "Total connections should be non-negative")
}

// TestRedisBasicOperations 测试Redis基本操作
func (suite *RedisIntegrationTestSuite) TestRedisBasicOperations() {
	suite.T().Log("=== Testing Redis Basic Operations ===")

	client := suite.redisConn.GetClient()

	// 测试字符串操作
	key := "test_string_key"
	value := "test_value"

	// Set
	err := client.Set(suite.ctx, key, value, 0).Err()
	suite.NoError(err, "Redis SET should succeed")

	// Get
	result, err := client.Get(suite.ctx, key).Result()
	suite.NoError(err, "Redis GET should succeed")
	suite.Equal(value, result, "Retrieved value should match")

	// Exists
	exists, err := client.Exists(suite.ctx, key).Result()
	suite.NoError(err, "Redis EXISTS should succeed")
	suite.Equal(int64(1), exists, "Key should exist")

	// Delete
	deleted, err := client.Del(suite.ctx, key).Result()
	suite.NoError(err, "Redis DEL should succeed")
	suite.Equal(int64(1), deleted, "One key should be deleted")

	// Verify deletion
	_, err = client.Get(suite.ctx, key).Result()
	suite.Error(err, "Getting deleted key should fail")
	suite.Equal(redis.Nil, err, "Should get redis.Nil error")
}

// TestRedisExpiration 测试Redis过期功能
func (suite *RedisIntegrationTestSuite) TestRedisExpiration() {
	suite.T().Log("=== Testing Redis Expiration ===")

	client := suite.redisConn.GetClient()

	key := "test_expiration_key"
	value := "test_value"
	expiration := 2 * time.Second

	// 设置带过期时间的key
	err := client.Set(suite.ctx, key, value, expiration).Err()
	suite.NoError(err, "Set with expiration should succeed")

	// 立即检查key存在
	result, err := client.Get(suite.ctx, key).Result()
	suite.NoError(err, "Get before expiration should succeed")
	suite.Equal(value, result, "Value should match")

	// 检查TTL
	ttl, err := client.TTL(suite.ctx, key).Result()
	suite.NoError(err, "TTL should succeed")
	suite.True(ttl > 0 && ttl <= expiration, "TTL should be positive and <= expiration")

	// 等待过期
	time.Sleep(expiration + 100*time.Millisecond)

	// 检查key已过期
	_, err = client.Get(suite.ctx, key).Result()
	suite.Error(err, "Get after expiration should fail")
	suite.Equal(redis.Nil, err, "Should get redis.Nil error")
}

// TestRedisHashOperations 测试Redis哈希操作
func (suite *RedisIntegrationTestSuite) TestRedisHashOperations() {
	suite.T().Log("=== Testing Redis Hash Operations ===")

	client := suite.redisConn.GetClient()

	hashKey := "test_hash"
	fields := map[string]interface{}{
		"id":          "task_001",
		"status":      "pending",
		"retry_count": 0,
		"created_at":  time.Now().Unix(),
	}

	// HMSet
	err := client.HMSet(suite.ctx, hashKey, fields).Err()
	suite.NoError(err, "HMSET should succeed")

	// HGetAll
	result, err := client.HGetAll(suite.ctx, hashKey).Result()
	suite.NoError(err, "HGETALL should succeed")
	suite.Equal("task_001", result["id"], "Hash field should match")
	suite.Equal("pending", result["status"], "Hash field should match")

	// HGet
	status, err := client.HGet(suite.ctx, hashKey, "status").Result()
	suite.NoError(err, "HGET should succeed")
	suite.Equal("pending", status, "Hash field value should match")

	// HSet single field
	err = client.HSet(suite.ctx, hashKey, "status", "running").Err()
	suite.NoError(err, "HSET should succeed")

	// Verify update
	updatedStatus, err := client.HGet(suite.ctx, hashKey, "status").Result()
	suite.NoError(err, "HGET after update should succeed")
	suite.Equal("running", updatedStatus, "Updated field should match")

	// HDel
	deleted, err := client.HDel(suite.ctx, hashKey, "retry_count").Result()
	suite.NoError(err, "HDEL should succeed")
	suite.Equal(int64(1), deleted, "One field should be deleted")

	// Verify field deletion
	_, err = client.HGet(suite.ctx, hashKey, "retry_count").Result()
	suite.Error(err, "Getting deleted field should fail")
}

// TestRedisListOperations 测试Redis列表操作
func (suite *RedisIntegrationTestSuite) TestRedisListOperations() {
	suite.T().Log("=== Testing Redis List Operations ===")

	client := suite.redisConn.GetClient()

	listKey := "test_list"
	values := []string{"item1", "item2", "item3"}

	// LPUSH
	for _, value := range values {
		err := client.LPush(suite.ctx, listKey, value).Err()
		suite.NoError(err, "LPUSH should succeed")
	}

	// LLEN
	length, err := client.LLen(suite.ctx, listKey).Result()
	suite.NoError(err, "LLEN should succeed")
	suite.Equal(int64(len(values)), length, "List length should match")

	// LRANGE
	items, err := client.LRange(suite.ctx, listKey, 0, -1).Result()
	suite.NoError(err, "LRANGE should succeed")
	suite.Len(items, len(values), "Should retrieve all items")

	// LPOP
	popped, err := client.LPop(suite.ctx, listKey).Result()
	suite.NoError(err, "LPOP should succeed")
	suite.Equal("item3", popped, "Last pushed item should be popped first")

	// RPUSH and RPOP
	err = client.RPush(suite.ctx, listKey, "item4").Err()
	suite.NoError(err, "RPUSH should succeed")

	rightPopped, err := client.RPop(suite.ctx, listKey).Result()
	suite.NoError(err, "RPOP should succeed")
	suite.Equal("item4", rightPopped, "Right pushed item should be right popped")
}

// TestRedisSetOperations 测试Redis集合操作
func (suite *RedisIntegrationTestSuite) TestRedisSetOperations() {
	suite.T().Log("=== Testing Redis Set Operations ===")

	client := suite.redisConn.GetClient()

	setKey := "test_set"
	members := []string{"member1", "member2", "member3"}

	// SADD
	for _, member := range members {
		err := client.SAdd(suite.ctx, setKey, member).Err()
		suite.NoError(err, "SADD should succeed")
	}

	// SCARD
	card, err := client.SCard(suite.ctx, setKey).Result()
	suite.NoError(err, "SCARD should succeed")
	suite.Equal(int64(len(members)), card, "Set cardinality should match")

	// SMEMBERS
	retrievedMembers, err := client.SMembers(suite.ctx, setKey).Result()
	suite.NoError(err, "SMEMBERS should succeed")
	suite.Len(retrievedMembers, len(members), "Should retrieve all members")

	// SISMEMBER
	exists, err := client.SIsMember(suite.ctx, setKey, "member1").Result()
	suite.NoError(err, "SISMEMBER should succeed")
	suite.True(exists, "Member should exist in set")

	// SREM
	removed, err := client.SRem(suite.ctx, setKey, "member2").Result()
	suite.NoError(err, "SREM should succeed")
	suite.Equal(int64(1), removed, "One member should be removed")

	// Verify removal
	exists, err = client.SIsMember(suite.ctx, setKey, "member2").Result()
	suite.NoError(err, "SISMEMBER after removal should succeed")
	suite.False(exists, "Removed member should not exist")
}

// TestRedisTaskCaching 测试任务缓存场景
func (suite *RedisIntegrationTestSuite) TestRedisTaskCaching() {
	suite.T().Log("=== Testing Redis Task Caching ===")

	client := suite.redisConn.GetClient()

	// 模拟任务缓存
	task := &model.Task{
		ID:           "test_cached_task_001",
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

	// 序列化任务
	taskData, err := json.Marshal(task)
	suite.Require().NoError(err, "Task serialization should succeed")

	// 缓存任务（设置5分钟过期）
	cacheKey := fmt.Sprintf("task:cache:%s", task.ID)
	err = client.Set(suite.ctx, cacheKey, taskData, 5*time.Minute).Err()
	suite.NoError(err, "Cache task should succeed")

	// 从缓存读取任务
	cachedData, err := client.Get(suite.ctx, cacheKey).Result()
	suite.NoError(err, "Get cached task should succeed")

	// 反序列化任务
	var cachedTask model.Task
	err = json.Unmarshal([]byte(cachedData), &cachedTask)
	suite.NoError(err, "Task deserialization should succeed")

	// 验证任务数据
	suite.Equal(task.ID, cachedTask.ID)
	suite.Equal(task.BusinessID, cachedTask.BusinessID)
	suite.Equal(task.CallbackURL, cachedTask.CallbackURL)
	suite.Equal(task.Status, cachedTask.Status)

	// 测试缓存键模式查询
	pattern := "task:cache:*"
	keys, err := client.Keys(suite.ctx, pattern).Result()
	suite.NoError(err, "Keys pattern search should succeed")
	suite.Contains(keys, cacheKey, "Cache key should be found")
}

// TestRedisLockMechanism 测试Redis分布式锁
func (suite *RedisIntegrationTestSuite) TestRedisLockMechanism() {
	suite.T().Log("=== Testing Redis Lock Mechanism ===")

	client := suite.redisConn.GetClient()

	lockKey := "test_distributed_lock"
	lockValue := "test_process_id"
	lockTTL := 30 * time.Second

	// 获取锁（使用SET NX EX）
	success, err := client.SetNX(suite.ctx, lockKey, lockValue, lockTTL).Result()
	suite.NoError(err, "Acquire lock should succeed")
	suite.True(success, "Should successfully acquire lock")

	// 尝试再次获取锁（应该失败）
	success2, err := client.SetNX(suite.ctx, lockKey, "another_process", lockTTL).Result()
	suite.NoError(err, "Second lock attempt should succeed")
	suite.False(success2, "Should fail to acquire existing lock")

	// 验证锁的值
	currentValue, err := client.Get(suite.ctx, lockKey).Result()
	suite.NoError(err, "Get lock value should succeed")
	suite.Equal(lockValue, currentValue, "Lock value should match")

	// 释放锁（使用Lua脚本确保原子性）
	luaScript := `
		if redis.call("get", KEYS[1]) == ARGV[1] then
			return redis.call("del", KEYS[1])
		else
			return 0
		end
	`

	result, err := client.Eval(suite.ctx, luaScript, []string{lockKey}, lockValue).Result()
	suite.NoError(err, "Release lock should succeed")
	suite.Equal(int64(1), result, "Lock should be successfully released")

	// 验证锁已释放
	_, err = client.Get(suite.ctx, lockKey).Result()
	suite.Error(err, "Getting released lock should fail")
	suite.Equal(redis.Nil, err, "Should get redis.Nil error")
}

// TestRedisPubSub 测试Redis发布订阅
func (suite *RedisIntegrationTestSuite) TestRedisPubSub() {
	suite.T().Log("=== Testing Redis Pub/Sub ===")

	client := suite.redisConn.GetClient()

	channel := "test_channel"
	message := "test_message"

	// 创建订阅者
	pubsub := client.Subscribe(suite.ctx, channel)
	defer pubsub.Close()

	// 等待订阅确认
	_, err := pubsub.Receive(suite.ctx)
	suite.NoError(err, "Subscribe should succeed")

	// 发布消息
	published, err := client.Publish(suite.ctx, channel, message).Result()
	suite.NoError(err, "Publish should succeed")
	suite.Equal(int64(1), published, "Message should be published to 1 subscriber")

	// 接收消息
	msg, err := pubsub.ReceiveMessage(suite.ctx)
	suite.NoError(err, "Receive message should succeed")
	suite.Equal(channel, msg.Channel, "Channel should match")
	suite.Equal(message, msg.Payload, "Message payload should match")
}

// TestRedisPipelineOperations 测试Redis管道操作
func (suite *RedisIntegrationTestSuite) TestRedisPipelineOperations() {
	suite.T().Log("=== Testing Redis Pipeline Operations ===")

	client := suite.redisConn.GetClient()

	// 创建管道
	pipe := client.Pipeline()

	// 批量添加命令到管道
	keys := make([]string, 10)
	for i := 0; i < 10; i++ {
		key := fmt.Sprintf("test_pipeline_key_%d", i)
		value := fmt.Sprintf("value_%d", i)
		keys[i] = key
		pipe.Set(suite.ctx, key, value, 0)
	}

	// 执行管道
	start := time.Now()
	cmds, err := pipe.Exec(suite.ctx)
	pipelineDuration := time.Since(start)

	suite.NoError(err, "Pipeline execution should succeed")
	suite.Len(cmds, 10, "Should have 10 commands executed")

	// 验证所有命令都成功
	for i, cmd := range cmds {
		suite.NoError(cmd.Err(), "Pipeline command %d should succeed", i)
	}

	// 比较管道操作与单独操作的性能
	start = time.Now()
	for i := 0; i < 10; i++ {
		key := fmt.Sprintf("test_individual_key_%d", i)
		value := fmt.Sprintf("value_%d", i)
		err := client.Set(suite.ctx, key, value, 0).Err()
		suite.NoError(err, "Individual set should succeed")
	}
	individualDuration := time.Since(start)

	suite.T().Logf("Pipeline duration: %v", pipelineDuration)
	suite.T().Logf("Individual duration: %v", individualDuration)

	// 管道操作通常应该更快
	suite.T().Logf("Pipeline speedup: %.2fx", float64(individualDuration)/float64(pipelineDuration))

	// 验证管道操作的结果
	for i := 0; i < 10; i++ {
		key := keys[i]
		value, err := client.Get(suite.ctx, key).Result()
		suite.NoError(err, "Get pipeline result should succeed")
		suite.Equal(fmt.Sprintf("value_%d", i), value, "Pipeline result should match")
	}
}

// TestRedisConcurrency 测试Redis并发访问
func (suite *RedisIntegrationTestSuite) TestRedisConcurrency() {
	suite.T().Log("=== Testing Redis Concurrency ===")

	client := suite.redisConn.GetClient()

	const numGoroutines = 20
	const operationsPerGoroutine = 50

	// 并发执行Redis操作
	errChan := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(goroutineID int) {
			for j := 0; j < operationsPerGoroutine; j++ {
				key := fmt.Sprintf("test_concurrent_key_%d_%d", goroutineID, j)
				value := fmt.Sprintf("value_%d_%d", goroutineID, j)

				// Set
				err := client.Set(suite.ctx, key, value, 0).Err()
				if err != nil {
					errChan <- err
					return
				}

				// Get
				result, err := client.Get(suite.ctx, key).Result()
				if err != nil {
					errChan <- err
					return
				}

				if result != value {
					errChan <- fmt.Errorf("value mismatch: expected %s, got %s", value, result)
					return
				}
			}
			errChan <- nil
		}(i)
	}

	// 等待所有goroutine完成
	for i := 0; i < numGoroutines; i++ {
		err := <-errChan
		suite.NoError(err, "Concurrent Redis operations should succeed")
	}

	// 验证数据完整性
	totalKeys := numGoroutines * operationsPerGoroutine
	keys, err := client.Keys(suite.ctx, "test_concurrent_key_*").Result()
	suite.NoError(err, "Keys search should succeed")
	suite.Len(keys, totalKeys, "Should have all keys created")
}

// TestRedisIntegration 运行Redis集成测试
func TestRedisIntegration(t *testing.T) {
	suite.Run(t, new(RedisIntegrationTestSuite))
}
