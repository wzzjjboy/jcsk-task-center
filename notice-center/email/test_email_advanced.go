package main

import (
	"encoding/json"
	"fmt"
	"time"

	"email-service/shared/attachment"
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

	// 创建测试附件
	testContent := []byte("这是一个测试附件的内容\n测试时间：" + time.Now().Format("2006-01-02 15:04:05"))
	testAttachment := &attachment.ProcessedAttachment{
		FileName:    "test.txt",
		Content:     testContent,
		ContentType: "text/plain",
		Size:        int64(len(testContent)),
	}

	fmt.Printf("✅ 创建测试附件: %s (大小: %d 字节)\n", testAttachment.FileName, testAttachment.Size)

	// 创建HTML邮件消息
	htmlContent := `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>邮件服务系统高级测试</title>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .header { background-color: #4CAF50; color: white; padding: 20px; text-align: center; }
        .content { padding: 20px; }
        .footer { background-color: #f1f1f1; padding: 10px; text-align: center; font-size: 12px; }
        .highlight { background-color: #ffeb3b; padding: 2px 4px; }
    </style>
</head>
<body>
    <div class="header">
        <h1>🚀 邮件服务系统高级测试</h1>
    </div>
    <div class="content">
        <h2>测试功能清单</h2>
        <ul>
            <li>✅ HTML邮件格式支持</li>
            <li>✅ 附件发送功能</li>
            <li>✅ QQ邮箱SMTP集成</li>
            <li>✅ 邮件模板渲染</li>
        </ul>
        
        <h3>系统信息</h3>
        <p><strong>发送时间：</strong> <span class="highlight">` + time.Now().Format("2006-01-02 15:04:05") + `</span></p>
        <p><strong>发送账号：</strong> 280238053@qq.com</p>
        <p><strong>SMTP服务器：</strong> smtp.qq.com:587</p>
        
        <h3>测试结果</h3>
        <p>如果您收到这封邮件，说明邮件服务系统的以下功能已经正常工作：</p>
        <ol>
            <li>SMTP连接和认证</li>
            <li>HTML邮件内容渲染</li>
            <li>附件处理和发送</li>
            <li>邮件格式化和编码</li>
        </ol>
    </div>
    <div class="footer">
        <p>此邮件由邮件服务系统自动发送 | 测试环境</p>
    </div>
</body>
</html>`

	message := &smtp.EmailMessage{
		To:          []string{"280238053@qq.com"},
		Subject:     "🧪 邮件服务系统高级功能测试 - " + time.Now().Format("2006-01-02 15:04:05"),
		Content:     htmlContent,
		ContentType: "html",
		Priority:    3,
		Attachments: []*attachment.ProcessedAttachment{testAttachment},
	}

	// 创建SMTP发送器
	sender := smtp.NewSMTPSender(30 * time.Second)

	// 发送邮件
	fmt.Println("发送高级测试邮件（包含HTML内容和附件）...")
	result := sender.SendEmail(account, message)

	// 输出结果
	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	fmt.Printf("发送结果:\n%s\n", resultJSON)

	if result.Success {
		fmt.Printf("✅ 高级邮件发送成功！\n")
		fmt.Printf("📧 消息ID: %s\n", result.MessageID)
		fmt.Printf("⏱️  发送耗时: %v\n", result.Duration)
		fmt.Printf("📎 附件数量: %d\n", len(message.Attachments))
		fmt.Printf("📄 邮件格式: %s\n", message.ContentType)
		fmt.Println("\n🎉 所有邮件功能测试通过！")
	} else {
		fmt.Printf("❌ 邮件发送失败: %s\n", result.ErrorMessage)
	}
}
