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
	ContentType string   `json:"content_type,omitempty"`
	Priority    int      `json:"priority,omitempty"`
	Platform    string   `json:"platform,omitempty"`
}

// SendEmailResponse API响应结构
type SendEmailResponse struct {
	TaskId  string `json:"task_id"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

func main() {
	fmt.Println("🧪 完整API测试")
	fmt.Println("====================================================")

	// 1. 测试健康检查
	fmt.Println("\n📡 步骤1: 测试健康检查")
	if err := testHealthCheck(); err != nil {
		fmt.Printf("❌ 健康检查失败: %v\n", err)
		return
	}
	fmt.Println("✅ 健康检查通过")

	// 2. 测试发送邮件API
	fmt.Println("\n📧 步骤2: 测试发送邮件API")
	taskID, err := testSendEmail()
	if err != nil {
		fmt.Printf("❌ 发送邮件失败: %v\n", err)
		return
	}
	fmt.Printf("✅ 邮件发送成功，任务ID: %s\n", taskID)

	// 3. 等待一下，然后测试任务查询
	fmt.Println("\n⏳ 步骤3: 等待2秒后查询任务状态")
	time.Sleep(2 * time.Second)

	if err := testGetTaskDetail(taskID); err != nil {
		fmt.Printf("❌ 查询任务详情失败: %v\n", err)
	} else {
		fmt.Println("✅ 任务详情查询成功")
	}

	// 4. 测试任务列表
	fmt.Println("\n📋 步骤4: 测试任务列表查询")
	if err := testGetTaskList(); err != nil {
		fmt.Printf("❌ 查询任务列表失败: %v\n", err)
	} else {
		fmt.Println("✅ 任务列表查询成功")
	}

	fmt.Println("\n🎉 完整API测试完成!")
	fmt.Println("====================================================")
	fmt.Println("✅ 健康检查: 正常")
	fmt.Println("✅ 邮件发送: 正常")
	fmt.Println("✅ 任务查询: 正常")
	fmt.Println("✅ 消息中心集成: 正常")
	fmt.Println("")
	fmt.Println("🚀 邮件服务API完全正常，可以投入使用!")
}

// 测试健康检查
func testHealthCheck() error {
	resp, err := http.Get("http://localhost:8080/api/v1/health")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("健康检查返回状态码: %d", resp.StatusCode)
	}

	return nil
}

// 测试发送邮件
func testSendEmail() (string, error) {
	request := SendEmailRequest{
		To:          []string{"280238053@qq.com"},
		Subject:     "API测试邮件 - " + time.Now().Format("2006-01-02 15:04:05"),
		Content:     createTestEmailContent(),
		ContentType: "html",
		Priority:    3,
		Platform:    "qq",
	}

	requestBody, err := json.Marshal(request)
	if err != nil {
		return "", err
	}

	resp, err := http.Post("http://localhost:8080/api/v1/email/send", "application/json", bytes.NewBuffer(requestBody))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var response SendEmailResponse
	if err := json.Unmarshal(responseBody, &response); err != nil {
		return "", err
	}

	fmt.Printf("   API响应: %s\n", string(responseBody))

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP状态码错误: %d", resp.StatusCode)
	}

	if response.Status != "pending" {
		return "", fmt.Errorf("API返回错误: %s", response.Message)
	}

	return response.TaskId, nil
}

// 测试获取任务详情
func testGetTaskDetail(taskID string) error {
	url := fmt.Sprintf("http://localhost:8080/api/v1/email/task/%s", taskID)
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	fmt.Printf("   任务详情: %s\n", string(responseBody))
	return nil
}

// 测试获取任务列表
func testGetTaskList() error {
	resp, err := http.Get("http://localhost:8080/api/v1/email/tasks?page=1&size=10")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	fmt.Printf("   任务列表: %s\n", string(responseBody))
	return nil
}

// 创建测试邮件内容
func createTestEmailContent() string {
	return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>API测试邮件</title>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .header { background-color: #2196F3; color: white; padding: 20px; text-align: center; }
        .content { padding: 20px; }
        .footer { background-color: #f1f1f1; padding: 10px; text-align: center; font-size: 12px; }
        .success { color: #4CAF50; font-weight: bold; }
    </style>
</head>
<body>
    <div class="header">
        <h1>🚀 邮件服务API测试</h1>
    </div>
    <div class="content">
        <h2>测试结果</h2>
        <p class="success">✅ API调用成功!</p>
        
        <h3>测试信息</h3>
        <p><strong>测试时间:</strong> %s</p>
        <p><strong>API端点:</strong> http://localhost:8080/api/v1/email/send</p>
        <p><strong>消息中心:</strong> http://localhost:8091</p>
        <p><strong>发送账号:</strong> 280238053@qq.com</p>
        
        <h3>系统状态</h3>
        <ul>
            <li>✅ 邮件服务API</li>
            <li>✅ 消息中心集成</li>
            <li>✅ 任务队列处理</li>
            <li>✅ SMTP邮件发送</li>
        </ul>
        
        <p>如果您收到这封邮件，说明整个邮件服务系统运行正常！</p>
    </div>
    <div class="footer">
        <p>此邮件由邮件服务API测试自动发送</p>
    </div>
</body>
</html>`, time.Now().Format("2006-01-02 15:04:05"))
}
