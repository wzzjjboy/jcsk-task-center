package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// SendEmailRequest API请求结构
type SendEmailRequest struct {
	To          []string `json:"to"`
	Cc          []string `json:"cc,omitempty"`
	Bcc         []string `json:"bcc,omitempty"`
	Subject     string   `json:"subject"`
	Content     string   `json:"content"`
	ContentType string   `json:"content_type"`
	Priority    int      `json:"priority"`
	ScheduleAt  string   `json:"schedule_at,omitempty"`
}

// SendEmailResponse API响应结构
type SendEmailResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		TaskID string `json:"task_id"`
	} `json:"data"`
}

func main() {
	// API服务地址
	apiURL := "http://localhost:8888/api/v1/email/send"

	// 创建邮件发送请求
	request := SendEmailRequest{
		To:          []string{"280238053@qq.com"},
		Subject:     "API测试邮件 - " + time.Now().Format("2006-01-02 15:04:05"),
		Content:     "这是通过API接口发送的测试邮件。\n\n发送时间：" + time.Now().Format("2006-01-02 15:04:05"),
		ContentType: "text",
		Priority:    3,
	}

	// 序列化请求
	requestBody, err := json.Marshal(request)
	if err != nil {
		fmt.Printf("❌ 序列化请求失败: %v\n", err)
		return
	}

	// 发送HTTP请求
	fmt.Println("📤 通过API发送邮件...")
	fmt.Printf("🔗 API地址: %s\n", apiURL)
	fmt.Printf("📧 收件人: %v\n", request.To)
	fmt.Printf("📝 主题: %s\n", request.Subject)

	resp, err := http.Post(apiURL, "application/json", bytes.NewBuffer(requestBody))
	if err != nil {
		fmt.Printf("❌ API请求失败: %v\n", err)
		fmt.Println("💡 请确保邮件服务已启动: go run email-service/emailservice.go -f email-service/etc/emailservice.yaml")
		return
	}
	defer resp.Body.Close()

	// 读取响应
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("❌ 读取响应失败: %v\n", err)
		return
	}

	// 解析响应
	var response SendEmailResponse
	if err := json.Unmarshal(responseBody, &response); err != nil {
		fmt.Printf("❌ 解析响应失败: %v\n", err)
		fmt.Printf("原始响应: %s\n", string(responseBody))
		return
	}

	// 输出结果
	fmt.Printf("\n📊 API响应结果:\n")
	fmt.Printf("HTTP状态码: %d\n", resp.StatusCode)
	fmt.Printf("响应代码: %d\n", response.Code)
	fmt.Printf("响应消息: %s\n", response.Message)

	if response.Code == 200 {
		fmt.Printf("✅ 邮件API调用成功！\n")
		fmt.Printf("📋 任务ID: %s\n", response.Data.TaskID)
		fmt.Println("\n🎉 邮件已提交到发送队列，请检查邮箱！")
	} else {
		fmt.Printf("❌ 邮件API调用失败\n")
	}

	// 格式化输出完整响应
	responseJSON, _ := json.MarshalIndent(response, "", "  ")
	fmt.Printf("\n📄 完整响应:\n%s\n", responseJSON)
}
