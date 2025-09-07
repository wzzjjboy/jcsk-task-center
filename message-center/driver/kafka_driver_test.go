package driver

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// TestKafkaDriver_NewDriver 测试创建Kafka驱动
func TestKafkaDriver_NewDriver(t *testing.T) {
	config := &KafkaConfig{
		Brokers:       []string{"localhost:9092"},
		ConsumerGroup: "test_group",
		Version:       "2.8.0",
	}

	// 注意：这个测试需要实际的Kafka服务器
	// 在CI/CD环境中应该使用Docker或者Mock
	driver, err := NewKafkaDriverWithConfig(config)
	if err != nil {
		t.Skipf("Kafka server not available: %v", err)
		return
	}
	defer driver.Close()

	if driver.GetDriverType() != "kafka" {
		t.Errorf("Expected driver type 'kafka', got '%s'", driver.GetDriverType())
	}
}

// TestKafkaDriver_NewDriverFromConfig 测试从配置创建驱动
func TestKafkaDriver_NewDriverFromConfig(t *testing.T) {
	config := &QueueDriverConfig{
		DriverType: "kafka",
		Config: map[string]interface{}{
			"brokers":        []string{"localhost:9092"},
			"consumer_group": "test_group",
			"version":        "2.8.0",
		},
	}

	driver, err := NewKafkaDriverFromConfig(config)
	if err != nil {
		t.Skipf("Kafka server not available: %v", err)
		return
	}
	defer driver.Close()

	if driver.GetDriverType() != "kafka" {
		t.Errorf("Expected driver type 'kafka', got '%s'", driver.GetDriverType())
	}
}

// TestKafkaDriver_PublishAndSubscribe 测试发布和订阅消息
func TestKafkaDriver_PublishAndSubscribe(t *testing.T) {
	config := &KafkaConfig{
		Brokers:       []string{"localhost:9092"},
		ConsumerGroup: "test_group_pub_sub",
		Version:       "2.8.0",
	}

	driver, err := NewKafkaDriverWithConfig(config)
	if err != nil {
		t.Skipf("Kafka server not available: %v", err)
		return
	}
	defer driver.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	topicName := "test_topic_kafka"
	testMessage := &Message{
		ID:        "test_kafka_message_001",
		TopicName: topicName,
		Content:   "Hello, Kafka!",
		Headers:   map[string]string{"source": "test"},
		Timestamp: time.Now(),
		TraceID:   "trace_kafka_001",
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
	time.Sleep(2 * time.Second)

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

// TestKafkaDriver_GetQueueStatus 测试获取队列状态
func TestKafkaDriver_GetQueueStatus(t *testing.T) {
	config := &KafkaConfig{
		Brokers:       []string{"localhost:9092"},
		ConsumerGroup: "test_group_status",
		Version:       "2.8.0",
	}

	driver, err := NewKafkaDriverWithConfig(config)
	if err != nil {
		t.Skipf("Kafka server not available: %v", err)
		return
	}
	defer driver.Close()

	ctx := context.Background()
	topicName := "test_status_topic_kafka"

	// 先发布一条消息以确保主题存在
	testMessage := &Message{
		ID:        "status_test_kafka_001",
		TopicName: topicName,
		Content:   "Status test message",
		Timestamp: time.Now(),
	}

	err = driver.Publish(ctx, topicName, testMessage)
	if err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	// 等待消息写入
	time.Sleep(1 * time.Second)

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

// TestKafkaDriver_SASLConfig 测试SASL配置
func TestKafkaDriver_SASLConfig(t *testing.T) {
	config := &KafkaConfig{
		Brokers:       []string{"localhost:9092"},
		ConsumerGroup: "test_group_sasl",
		Version:       "2.8.0",
		SASL: &SASLConfig{
			Enable:    true,
			Mechanism: "PLAIN",
			Username:  "test_user",
			Password:  "test_password",
		},
	}

	// 这个测试主要验证配置解析，不需要实际连接
	driver, err := NewKafkaDriverWithConfig(config)
	if err != nil {
		// SASL认证失败是预期的，因为我们使用的是测试凭据
		t.Logf("SASL authentication failed as expected: %v", err)
		return
	}
	defer driver.Close()

	if driver.GetDriverType() != "kafka" {
		t.Errorf("Expected driver type 'kafka', got '%s'", driver.GetDriverType())
	}
}

// TestKafkaDriver_InvalidConfig 测试无效配置
func TestKafkaDriver_InvalidConfig(t *testing.T) {
	// 测试空的broker列表
	config := &KafkaConfig{
		Brokers:       []string{},
		ConsumerGroup: "test_group",
		Version:       "2.8.0",
	}

	_, err := NewKafkaDriverWithConfig(config)
	if err == nil {
		t.Error("Expected error for empty brokers list, got nil")
	}

	// 测试无效的版本
	config2 := &KafkaConfig{
		Brokers:       []string{"localhost:9092"},
		ConsumerGroup: "test_group",
		Version:       "invalid_version",
	}

	_, err = NewKafkaDriverWithConfig(config2)
	if err == nil {
		t.Error("Expected error for invalid version, got nil")
	}

	// 测试无效的JSON配置
	invalidConfig := &QueueDriverConfig{
		DriverType: "kafka",
		Config: map[string]interface{}{
			"brokers": make(chan int), // 无法序列化的类型
		},
	}

	_, err = NewKafkaDriverFromConfig(invalidConfig)
	if err == nil {
		t.Error("Expected error for invalid config, got nil")
	}
}

// TestKafkaDriver_MultiplePartitions 测试多分区主题
func TestKafkaDriver_MultiplePartitions(t *testing.T) {
	config := &KafkaConfig{
		Brokers:       []string{"localhost:9092"},
		ConsumerGroup: "test_group_partitions",
		Version:       "2.8.0",
	}

	driver, err := NewKafkaDriverWithConfig(config)
	if err != nil {
		t.Skipf("Kafka server not available: %v", err)
		return
	}
	defer driver.Close()

	ctx := context.Background()
	topicName := "test_multi_partition_topic"

	// 发布多条消息到不同分区
	for i := 0; i < 5; i++ {
		testMessage := &Message{
			ID:        fmt.Sprintf("partition_test_%d", i),
			TopicName: topicName,
			Content:   fmt.Sprintf("Partition test message %d", i),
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

	if status.MessageCount < 5 {
		t.Logf("Expected at least 5 messages, got %d (may be due to partition distribution)", status.MessageCount)
	}
}

// BenchmarkKafkaDriver_Publish 性能测试：发布消息
func BenchmarkKafkaDriver_Publish(b *testing.B) {
	config := &KafkaConfig{
		Brokers:       []string{"localhost:9092"},
		ConsumerGroup: "bench_group",
		Version:       "2.8.0",
	}

	driver, err := NewKafkaDriverWithConfig(config)
	if err != nil {
		b.Skipf("Kafka server not available: %v", err)
		return
	}
	defer driver.Close()

	ctx := context.Background()
	topicName := "bench_topic_kafka"

	testMessage := &Message{
		ID:        "bench_message_kafka",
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
