package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"email-service/shared/model"
	"email-service/shared/smtp"
)

func main() {
	// 创建测试邮件账号（使用QQ邮箱配置）
	account := &model.EmailAccounts{
		Id:        "test_qq_account",
		Name:      "QQ邮箱测试账号",
		Platform:  "qq",
		Host:      "smtp.qq.com",
		Port:      587,
		Username:  "280238053@qq.com",
		Password:  "migloydikdpabjfj",
		EnableSsl: true,
		Weight:    100,
		Status:    "active",
	}

	// 创建邮件消息
	message := &smtp.EmailMessage{
		To:          []string{"280238053@qq.com"},
		Subject:     "邮件服务系统测试",
		Content:     "<h1>测试邮件</h1><p>这是一封来自邮件服务系统的测试邮件。</p><p>发送时间：" + time.Now().Format("2006-01-02 15:04:05") + "</p>",
		ContentType: "html",
		Priority:    3,
	}

	// 创建SMTP发送器
	sender := smtp.NewSMTPSender(30 * time.Second)

	// 测试连接
	fmt.Println("测试SMTP连接...")
	if err := sender.TestConnection(account); err != nil {
		log.Fatalf("SMTP连接测试失败: %v", err)
	}
	fmt.Println("SMTP连接测试成功！")

	// 发送邮件
	fmt.Println("发送测试邮件...")
	result := sender.SendEmail(account, message)

	// 输出结果
	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	fmt.Printf("发送结果:\n%s\n", resultJSON)

	if result.Success {
		fmt.Printf("✅ 邮件发送成功！耗时: %v\n", result.Duration)
		if result.MessageID != "" {
			fmt.Printf("📧 消息ID: %s\n", result.MessageID)
		}
	} else {
		fmt.Printf("❌ 邮件发送失败: %s\n", result.ErrorMessage)
	}
}
