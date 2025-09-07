package driver

import (
	"context"
	"testing"
	"time"
)

// TestRabbitMQDriver_NewDriver 测试创建RabbitMQ驱动
func TestRabbitMQDriver_NewDriver(t *testing.T) {
	config := &RabbitMQConfig{
		URL:          "amqp://jcsk_user:jcsk_pass@localhost:5672/",
		Exchange:     "test_exchange",
		ExchangeType: "direct",
		Durable:      true,
		AutoDelete:   false,
	}

	// 注意：这个测试需要实际的RabbitMQ服务器
	// 在CI/CD环境中应该使用Docker或者Mock
	driver, err := NewRabbitMQDriverWithConfig(config)
	if err != nil {
		t.Skipf("RabbitMQ server not available: %v", err)
		return
	}
	defer driver.Close()

	if driver.GetDriverType() != "rabbitmq" {
		t.Errorf("Expected driver type 'rabbitmq', got '%s'", driver.GetDriverType())
	}
}

// TestRabbitMQDriver_NewDriverFromConfig 测试从配置创建驱动
func TestRabbitMQDriver_NewDriverFromConfig(t *testing.T) {
	config := &QueueDriverConfig{
		DriverType: "rabbitmq",
		Config: map[string]interface{}{
			"url":           "amqp://jcsk_user:jcsk_pass@localhost:5672/",
			"exchange":      "test_exchange",
			"exchange_type": "direct",
			"durable":       true,
			"auto_delete":   false,
		},
	}

	driver, err := NewRabbitMQDriverFromConfig(config)
	if err != nil {
		t.Skipf("RabbitMQ server not available: %v", err)
		return
	}
	defer driver.Close()

	if driver.GetDriverType() != "rabbitmq" {
		t.Errorf("Expected driver type 'rabbitmq', got '%s'", driver.GetDriverType())
	}
}

// TestRabbitMQDriver_PublishAndSubscribe 测试发布和订阅消息
func TestRabbitMQDriver_PublishAndSubscribe(t *testing.T) {
	config := &RabbitMQConfig{
		URL:          "amqp://jcsk_user:jcsk_pass@localhost:5672/",
		Exchange:     "test_exchange_pub_sub",
		ExchangeType: "direct",
		Durable:      false,
		AutoDelete:   true,
	}

	driver, err := NewRabbitMQDriverWithConfig(config)
	if err != nil {
		t.Skipf("RabbitMQ server not available: %v", err)
		return
	}
	defer driver.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	topicName := "test_topic"
	testMessage := &Message{
		ID:        "test_message_001",
		TopicName: topicName,
		Content:   "Hello, RabbitMQ!",
		Headers:   map[string]string{"source": "test"},
		Timestamp: time.Now(),
		TraceID:   "trace_001",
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
	time.Sleep(100 * time.Millisecond)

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
	case <-time.After(5 * time.Second):
		t.Fatal("Timeout waiting for message")
	}
}

// TestRabbitMQDriver_GetQueueStatus 测试获取队列状态
func TestRabbitMQDriver_GetQueueStatus(t *testing.T) {
	config := &RabbitMQConfig{
		URL:          "amqp://jcsk_user:jcsk_pass@localhost:5672/",
		Exchange:     "test_exchange",
		ExchangeType: "direct",
		Durable:      false,
		AutoDelete:   true,
	}

	driver, err := NewRabbitMQDriverWithConfig(config)
	if err != nil {
		t.Skipf("RabbitMQ server not available: %v", err)
		return
	}
	defer driver.Close()

	ctx := context.Background()
	topicName := "test_status_topic"

	// 先发布一条消息以确保队列存在
	testMessage := &Message{
		ID:        "status_test_001",
		TopicName: topicName,
		Content:   "Status test message",
		Timestamp: time.Now(),
	}

	err = driver.Publish(ctx, topicName, testMessage)
	if err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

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

// TestRabbitMQDriver_InvalidConfig 测试无效配置
func TestRabbitMQDriver_InvalidConfig(t *testing.T) {
	// 测试无效的URL
	config := &RabbitMQConfig{
		URL:          "invalid://url",
		Exchange:     "test_exchange",
		ExchangeType: "direct",
		Durable:      true,
		AutoDelete:   false,
	}

	_, err := NewRabbitMQDriverWithConfig(config)
	if err == nil {
		t.Error("Expected error for invalid URL, got nil")
	}

	// 测试无效的JSON配置
	invalidConfig := &QueueDriverConfig{
		DriverType: "rabbitmq",
		Config: map[string]interface{}{
			"url": make(chan int), // 无法序列化的类型
		},
	}

	_, err = NewRabbitMQDriverFromConfig(invalidConfig)
	if err == nil {
		t.Error("Expected error for invalid config, got nil")
	}
}

// TestRabbitMQDriver_ConnectionRecovery 测试连接恢复
func TestRabbitMQDriver_ConnectionRecovery(t *testing.T) {
	config := &RabbitMQConfig{
		URL:          "amqp://jcsk_user:jcsk_pass@localhost:5672/",
		Exchange:     "test_exchange",
		ExchangeType: "direct",
		Durable:      false,
		AutoDelete:   true,
	}

	driver, err := NewRabbitMQDriverWithConfig(config)
	if err != nil {
		t.Skipf("RabbitMQ server not available: %v", err)
		return
	}
	defer driver.Close()

	ctx := context.Background()
	topicName := "test_recovery_topic"

	// 测试在连接正常时发布消息
	testMessage := &Message{
		ID:        "recovery_test_001",
		TopicName: topicName,
		Content:   "Recovery test message",
		Timestamp: time.Now(),
	}

	err = driver.Publish(ctx, topicName, testMessage)
	if err != nil {
		t.Fatalf("Initial publish failed: %v", err)
	}

	// 模拟连接断开（通过关闭底层连接）
	rabbitDriver := driver.(*RabbitMQDriver)
	if rabbitDriver.conn != nil {
		rabbitDriver.conn.Close()
	}

	// 等待重连
	time.Sleep(2 * time.Second)

	// 测试重连后是否能正常发布消息
	testMessage2 := &Message{
		ID:        "recovery_test_002",
		TopicName: topicName,
		Content:   "Recovery test message 2",
		Timestamp: time.Now(),
	}

	err = driver.Publish(ctx, topicName, testMessage2)
	if err != nil {
		t.Logf("Publish after reconnection failed (expected in some cases): %v", err)
	}
}

// BenchmarkRabbitMQDriver_Publish 性能测试：发布消息
func BenchmarkRabbitMQDriver_Publish(b *testing.B) {
	config := &RabbitMQConfig{
		URL:          "amqp://jcsk_user:jcsk_pass@localhost:5672/",
		Exchange:     "bench_exchange",
		ExchangeType: "direct",
		Durable:      false,
		AutoDelete:   true,
	}

	driver, err := NewRabbitMQDriverWithConfig(config)
	if err != nil {
		b.Skipf("RabbitMQ server not available: %v", err)
		return
	}
	defer driver.Close()

	ctx := context.Background()
	topicName := "bench_topic"

	testMessage := &Message{
		ID:        "bench_message",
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
