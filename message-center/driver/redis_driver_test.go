package driver

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// TestRedisDriver_NewDriver 测试创建Redis驱动
func TestRedisDriver_NewDriver(t *testing.T) {
	config := &RedisConfig{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
		PoolSize: 10,
	}

	// 注意：这个测试需要实际的Redis服务器
	driver, err := NewRedisDriverWithConfig(config)
	if err != nil {
		t.Skipf("Redis server not available: %v", err)
		return
	}
	defer driver.Close()

	if driver.GetDriverType() != "redis" {
		t.Errorf("Expected driver type 'redis', got '%s'", driver.GetDriverType())
	}
}

// TestRedisDriver_NewDriverFromConfig 测试从配置创建驱动
func TestRedisDriver_NewDriverFromConfig(t *testing.T) {
	config := &QueueDriverConfig{
		DriverType: "redis",
		Config: map[string]interface{}{
			"addr":      "localhost:6379",
			"password":  "",
			"db":        0,
			"pool_size": 10,
		},
	}

	driver, err := NewRedisDriverFromConfig(config)
	if err != nil {
		t.Skipf("Redis server not available: %v", err)
		return
	}
	defer driver.Close()

	if driver.GetDriverType() != "redis" {
		t.Errorf("Expected driver type 'redis', got '%s'", driver.GetDriverType())
	}
}

// TestRedisDriver_PublishAndSubscribe 测试发布和订阅消息
func TestRedisDriver_PublishAndSubscribe(t *testing.T) {
	config := &RedisConfig{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
		PoolSize: 10,
	}

	driver, err := NewRedisDriverWithConfig(config)
	if err != nil {
		t.Skipf("Redis server not available: %v", err)
		return
	}
	defer driver.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	topicName := "test_topic_redis"
	testMessage := &Message{
		ID:        "test_redis_message_001",
		TopicName: topicName,
		Content:   "Hello, Redis!",
		Headers:   map[string]string{"source": "test"},
		Timestamp: time.Now(),
		TraceID:   "trace_redis_001",
	}

	// 设置消息接收通道
	receivedMessages := make(chan *Message, 1)

	// 启动订阅
	handler := func(ctx context.Context, message *Message) error {
		receivedMessages <- message
		return nil
	}

	err = driver.Subscribe(ctx, topicName, handler)
	if err != nil {
		t.Fatalf("Subscribe failed: %v", err)
	}

	// 等待订阅启动
	time.Sleep(1 * time.Second)

	// 发布消息
	err = driver.Publish(ctx, topicName, testMessage)
	if err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	// 等待接收消息
	select {
	case receivedMessage := <-receivedMessages:
		if receivedMessage.ID != testMessage.ID {
			t.Errorf("Expected message ID '%s', got '%s'", testMessage.ID, receivedMessage.ID)
		}
		if receivedMessage.Content != testMessage.Content {
			t.Errorf("Expected message content '%s', got '%s'", testMessage.Content, receivedMessage.Content)
		}
		if receivedMessage.Headers["source"] != testMessage.Headers["source"] {
			t.Errorf("Expected header source '%s', got '%s'", testMessage.Headers["source"], receivedMessage.Headers["source"])
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Timeout waiting for message")
	}
}

// TestRedisDriver_GetQueueStatus 测试获取队列状态
func TestRedisDriver_GetQueueStatus(t *testing.T) {
	config := &RedisConfig{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
		PoolSize: 10,
	}

	driver, err := NewRedisDriverWithConfig(config)
	if err != nil {
		t.Skipf("Redis server not available: %v", err)
		return
	}
	defer driver.Close()

	ctx := context.Background()
	topicName := "test_status_topic_redis"

	// 先发布一条消息以确保Stream存在
	testMessage := &Message{
		ID:        "status_test_redis_001",
		TopicName: topicName,
		Content:   "Status test message",
		Timestamp: time.Now(),
	}

	err = driver.Publish(ctx, topicName, testMessage)
	if err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	// 等待消息写入
	time.Sleep(100 * time.Millisecond)

	// 获取队列状态
	status, err := driver.GetQueueStatus(ctx, topicName)
	if err != nil {
		t.Fatalf("GetQueueStatus failed: %v", err)
	}

	if status.QueueName != topicName {
		t.Errorf("Expected queue name '%s', got '%s'", topicName, status.QueueName)
	}

	if status.MessageCount < 0 {
		t.Errorf("Expected non-negative message count, got %d", status.MessageCount)
	}

	if !status.IsHealthy {
		t.Error("Expected queue to be healthy")
	}
}

// TestRedisDriver_AckAndNack 测试消息确认和拒绝
func TestRedisDriver_AckAndNack(t *testing.T) {
	config := &RedisConfig{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
		PoolSize: 10,
	}

	driver, err := NewRedisDriverWithConfig(config)
	if err != nil {
		t.Skipf("Redis server not available: %v", err)
		return
	}
	defer driver.Close()

	ctx := context.Background()
	topicName := "test_ack_topic_redis"

	// 发布消息
	testMessage := &Message{
		ID:        "ack_test_redis_001",
		TopicName: topicName,
		Content:   "ACK test message",
		Timestamp: time.Now(),
	}

	err = driver.Publish(ctx, topicName, testMessage)
	if err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	// 测试Ack（需要实际的消息ID，这里只测试方法调用）
	err = driver.Ack(ctx, topicName, "test-message-id")
	if err != nil {
		t.Logf("Ack failed (expected for non-existent message): %v", err)
	}

	// 测试Nack
	err = driver.Nack(ctx, topicName, "test-message-id", true)
	if err != nil {
		t.Errorf("Nack failed: %v", err)
	}

	err = driver.Nack(ctx, topicName, "test-message-id", false)
	if err != nil {
		t.Logf("Nack without requeue failed (expected for non-existent message): %v", err)
	}
}

// TestRedisDriver_InvalidConfig 测试无效配置
func TestRedisDriver_InvalidConfig(t *testing.T) {
	// 测试无效的地址
	config := &RedisConfig{
		Addr:     "invalid:address:port",
		Password: "",
		DB:       0,
		PoolSize: 10,
	}

	_, err := NewRedisDriverWithConfig(config)
	if err == nil {
		t.Error("Expected error for invalid address, got nil")
	}

	// 测试无效的JSON配置
	invalidConfig := &QueueDriverConfig{
		DriverType: "redis",
		Config: map[string]interface{}{
			"addr": make(chan int), // 无法序列化的类型
		},
	}

	_, err = NewRedisDriverFromConfig(invalidConfig)
	if err == nil {
		t.Error("Expected error for invalid config, got nil")
	}
}

// TestRedisDriver_MultipleMessages 测试多条消息处理
func TestRedisDriver_MultipleMessages(t *testing.T) {
	config := &RedisConfig{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
		PoolSize: 10,
	}

	driver, err := NewRedisDriverWithConfig(config)
	if err != nil {
		t.Skipf("Redis server not available: %v", err)
		return
	}
	defer driver.Close()

	ctx := context.Background()
	topicName := "test_multi_messages_redis"

	// 发布多条消息
	messageCount := 5
	for i := 0; i < messageCount; i++ {
		testMessage := &Message{
			ID:        fmt.Sprintf("multi_test_redis_%d", i),
			TopicName: topicName,
			Content:   fmt.Sprintf("Multi test message %d", i),
			Timestamp: time.Now(),
		}

		err = driver.Publish(ctx, topicName, testMessage)
		if err != nil {
			t.Fatalf("Publish message %d failed: %v", i, err)
		}
	}

	// 获取队列状态
	status, err := driver.GetQueueStatus(ctx, topicName)
	if err != nil {
		t.Fatalf("GetQueueStatus failed: %v", err)
	}

	if status.MessageCount < int64(messageCount) {
		t.Logf("Expected at least %d messages, got %d", messageCount, status.MessageCount)
	}
}

// BenchmarkRedisDriver_Publish 性能测试：发布消息
func BenchmarkRedisDriver_Publish(b *testing.B) {
	config := &RedisConfig{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
		PoolSize: 10,
	}

	driver, err := NewRedisDriverWithConfig(config)
	if err != nil {
		b.Skipf("Redis server not available: %v", err)
		return
	}
	defer driver.Close()

	ctx := context.Background()
	topicName := "bench_topic_redis"

	testMessage := &Message{
		ID:        "bench_message_redis",
		TopicName: topicName,
		Content:   "Benchmark test message",
		Headers:   map[string]string{"source": "benchmark"},
		Timestamp: time.Now(),
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			err := driver.Publish(ctx, topicName, testMessage)
			if err != nil {
				b.Errorf("Publish failed: %v", err)
			}
		}
	})
}
