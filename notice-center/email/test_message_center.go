package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"email-service/shared/config"
	"email-service/shared/messagecenter"
)

func main() {
	fmt.Println("🧪 测试消息中心集成...")

	// 创建消息中心配置
	cfg := config.MessageCenterConfig{
		BaseURL:    "http://localhost:8091",
		Timeout:    30,
		APIKey:     "",
		Topic:      "email_tasks",
		RetryTimes: 3,
	}

	// 创建消息中心客户端
	client := messagecenter.NewMessageCenterClient(cfg)

	// 测试健康检查
	fmt.Println("📡 测试消息中心健康检查...")
	ctx := context.Background()
	healthResp, err := client.HealthCheck(ctx)
	if err != nil {
		fmt.Printf("❌ 消息中心健康检查失败: %v\n", err)
		fmt.Println("💡 请确保消息中心服务已启动在 http://localhost:8091")
		return
	}
	fmt.Printf("✅ 消息中心健康检查通过，状态: %s\n", healthResp.Status)

	// 准备测试邮件任务数据
	emailTaskData := map[string]interface{}{
		"task_id":      "test_task_" + fmt.Sprintf("%d", time.Now().Unix()),
		"to":           []string{"280238053@qq.com"},
		"cc":           []string{},
		"bcc":          []string{},
		"subject":      "消息中心集成测试 - " + time.Now().Format("2006-01-02 15:04:05"),
		"content":      "这是通过消息中心发送的测试邮件。\n\n发送时间：" + time.Now().Format("2006-01-02 15:04:05"),
		"content_type": "text",
		"priority":     3,
		"platform":     "qq",
		"attachments":  []interface{}{},
		"callback_url": "http://localhost:8888/api/v1/email/callback",
		"created_at":   time.Now(),
	}

	// 发送邮件任务到消息中心
	fmt.Println("📤 发送邮件任务到消息中心...")
	taskID, err := client.SendEmailTask(ctx, emailTaskData, nil, 3)
	if err != nil {
		fmt.Printf("❌ 发送任务失败: %v\n", err)
		return
	}

	fmt.Printf("✅ 任务发送成功！\n")
	fmt.Printf("📋 任务ID: %s\n", taskID)

	// 等待一段时间后查询任务状态
	fmt.Println("⏳ 等待3秒后查询任务状态...")
	time.Sleep(3 * time.Second)

	// 查询任务状态
	fmt.Println("🔍 查询任务状态...")
	status, err := client.GetTaskStatus(ctx, taskID)
	if err != nil {
		fmt.Printf("❌ 查询任务状态失败: %v\n", err)
	} else {
		statusJSON, _ := json.MarshalIndent(status, "", "  ")
		fmt.Printf("📊 任务状态:\n%s\n", statusJSON)
	}

	// 测试直接发布消息
	fmt.Println("\n🧪 测试直接发布消息...")

	// 将邮件数据序列化为JSON字符串
	contentBytes, _ := json.Marshal(emailTaskData)

	req := &messagecenter.PublishMessageRequest{
		TopicName: "email_tasks",
		Content:   string(contentBytes),
		Headers: map[string]string{
			"Content-Type": "application/json",
			"Priority":     "3",
		},
		TraceId: fmt.Sprintf("test_trace_%d", time.Now().Unix()),
	}

	response, err := client.PublishMessage(ctx, req)
	if err != nil {
		fmt.Printf("❌ 直接发布消息失败: %v\n", err)
	} else {
		responseJSON, _ := json.MarshalIndent(response, "", "  ")
		fmt.Printf("✅ 直接发布消息成功:\n%s\n", responseJSON)
	}

	fmt.Println("\n🎉 消息中心集成测试完成！")
	fmt.Println("💡 如果消息中心服务正常运行，邮件任务应该已经提交到队列中")
}
