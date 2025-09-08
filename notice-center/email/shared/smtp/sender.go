package smtp

import (
	"crypto/tls"
	"fmt"
	"io"
	"strings"
	"time"

	"email-service/shared/attachment"
	"email-service/shared/errors"
	"email-service/shared/model"
	"email-service/shared/utils"

	"gopkg.in/gomail.v2"
)

// SMTPSender SMTP邮件发送器
type SMTPSender struct {
	timeout time.Duration
}

// NewSMTPSender 创建SMTP发送器
func NewSMTPSender(timeout time.Duration) *SMTPSender {
	return &SMTPSender{
		timeout: timeout,
	}
}

// EmailMessage 邮件消息
type EmailMessage struct {
	To          []string                          `json:"to"`
	Cc          []string                          `json:"cc"`
	Bcc         []string                          `json:"bcc"`
	Subject     string                            `json:"subject"`
	Content     string                            `json:"content"`
	ContentType string                            `json:"content_type"`
	Attachments []*attachment.ProcessedAttachment `json:"attachments"`
	Priority    int                               `json:"priority"`
}

// SendResult 发送结果
type SendResult struct {
	Success      bool          `json:"success"`
	MessageID    string        `json:"message_id,omitempty"`
	ErrorMessage string        `json:"error_message,omitempty"`
	Duration     time.Duration `json:"duration"`
}

// SendEmail 发送邮件
func (s *SMTPSender) SendEmail(account *model.EmailAccounts, message *EmailMessage) *SendResult {
	startTime := time.Now()

	// 创建邮件消息
	m := gomail.NewMessage()

	// 设置发件人
	m.SetHeader("From", account.Username)

	// 设置收件人
	if len(message.To) > 0 {
		m.SetHeader("To", message.To...)
	}

	// 设置抄送
	if len(message.Cc) > 0 {
		m.SetHeader("Cc", message.Cc...)
	}

	// 设置密送
	if len(message.Bcc) > 0 {
		m.SetHeader("Bcc", message.Bcc...)
	}

	// 设置主题
	m.SetHeader("Subject", message.Subject)

	// 设置优先级
	if message.Priority >= 1 && message.Priority <= 5 {
		priorityMap := map[int]string{
			1: "1 (Highest)",
			2: "2 (High)",
			3: "3 (Normal)",
			4: "4 (Low)",
			5: "5 (Lowest)",
		}
		m.SetHeader("X-Priority", priorityMap[message.Priority])
	}

	// 设置内容
	contentType := "text/html"
	if strings.ToLower(message.ContentType) == "text" || strings.ToLower(message.ContentType) == "plain" {
		contentType = "text/plain"
	}
	m.SetBody(contentType, message.Content)

	// 添加附件
	for _, att := range message.Attachments {
		m.Attach(att.FileName, gomail.SetCopyFunc(func(w io.Writer) error {
			_, err := w.Write(att.Content)
			return err
		}))
	}

	// 创建SMTP拨号器
	d := gomail.NewDialer(account.Host, int(account.Port), account.Username, account.Password)

	// 设置TLS配置
	if account.EnableSsl {
		d.TLSConfig = &tls.Config{
			ServerName:         account.Host,
			InsecureSkipVerify: false,
		}
	} else {
		d.TLSConfig = nil
		d.SSL = false
	}

	// 注意：gomail.v2 不直接支持超时设置，这里移除该行
	// 超时控制可以通过context或其他方式实现

	// 发送邮件
	if err := d.DialAndSend(m); err != nil {
		duration := time.Since(startTime)
		return &SendResult{
			Success:      false,
			ErrorMessage: err.Error(),
			Duration:     duration,
		}
	}

	duration := time.Since(startTime)
	return &SendResult{
		Success:   true,
		MessageID: generateMessageID(),
		Duration:  duration,
	}
}

// TestConnection 测试连接
func (s *SMTPSender) TestConnection(account *model.EmailAccounts) error {
	// 创建SMTP拨号器
	d := gomail.NewDialer(account.Host, int(account.Port), account.Username, account.Password)

	// 设置TLS配置
	if account.EnableSsl {
		d.TLSConfig = &tls.Config{
			ServerName:         account.Host,
			InsecureSkipVerify: false,
		}
	} else {
		d.TLSConfig = nil
		d.SSL = false
	}

	// 注意：gomail.v2 不直接支持超时设置，这里移除该行
	// 超时控制可以通过context或其他方式实现

	// 测试连接
	closer, err := d.Dial()
	if err != nil {
		return err
	}
	defer closer.Close()

	return nil
}

// ValidateAccount 验证账号配置
func (s *SMTPSender) ValidateAccount(account *model.EmailAccounts) error {
	if account.Host == "" {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "SMTP host is required")
	}

	if account.Port <= 0 || account.Port > 65535 {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "invalid SMTP port")
	}

	if account.Username == "" {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "SMTP username is required")
	}

	if account.Password == "" {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "SMTP password is required")
	}

	if !utils.ValidateEmail(account.Username) {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "invalid email address in username")
	}

	return nil
}

// GetSMTPError 解析SMTP错误
func (s *SMTPSender) GetSMTPError(err error) (code string, message string, permanent bool) {
	if err == nil {
		return "", "", false
	}

	errStr := err.Error()

	// 常见的SMTP错误码
	if strings.Contains(errStr, "550") {
		return "550", "Mailbox unavailable", true
	}
	if strings.Contains(errStr, "551") {
		return "551", "User not local", true
	}
	if strings.Contains(errStr, "552") {
		return "552", "Exceeded storage allocation", false
	}
	if strings.Contains(errStr, "553") {
		return "553", "Mailbox name not allowed", true
	}
	if strings.Contains(errStr, "554") {
		return "554", "Transaction failed", true
	}
	if strings.Contains(errStr, "421") {
		return "421", "Service not available", false
	}
	if strings.Contains(errStr, "450") {
		return "450", "Mailbox temporarily unavailable", false
	}
	if strings.Contains(errStr, "451") {
		return "451", "Local error in processing", false
	}
	if strings.Contains(errStr, "452") {
		return "452", "Insufficient system storage", false
	}
	if strings.Contains(errStr, "535") {
		return "535", "Authentication failed", true
	}

	// 网络相关错误
	if strings.Contains(errStr, "timeout") || strings.Contains(errStr, "deadline exceeded") {
		return "timeout", "Connection timeout", false
	}
	if strings.Contains(errStr, "connection refused") {
		return "connection_refused", "Connection refused", false
	}
	if strings.Contains(errStr, "no such host") {
		return "dns_error", "DNS resolution failed", true
	}

	// 认证相关错误
	if strings.Contains(errStr, "authentication") || strings.Contains(errStr, "login") {
		return "auth_error", "Authentication failed", true
	}

	// TLS相关错误
	if strings.Contains(errStr, "tls") || strings.Contains(errStr, "certificate") {
		return "tls_error", "TLS/SSL error", true
	}

	// 默认为临时错误
	return "unknown", errStr, false
}

// generateMessageID 生成消息ID
func generateMessageID() string {
	return fmt.Sprintf("<%s@email-service>", utils.GenerateID("msg"))
}

// GetRecommendedSettings 获取推荐的SMTP设置
func GetRecommendedSettings(platform string) map[string]interface{} {
	settings := map[string]interface{}{
		"timeout": 30,
		"ssl":     true,
	}

	switch strings.ToLower(platform) {
	case "gmail":
		settings["host"] = "smtp.gmail.com"
		settings["port"] = 587
		settings["ssl"] = true
	case "outlook", "hotmail":
		settings["host"] = "smtp-mail.outlook.com"
		settings["port"] = 587
		settings["ssl"] = true
	case "yahoo":
		settings["host"] = "smtp.mail.yahoo.com"
		settings["port"] = 587
		settings["ssl"] = true
	case "qq":
		settings["host"] = "smtp.qq.com"
		settings["port"] = 587
		settings["ssl"] = true
	case "163":
		settings["host"] = "smtp.163.com"
		settings["port"] = 25
		settings["ssl"] = false
	case "126":
		settings["host"] = "smtp.126.com"
		settings["port"] = 25
		settings["ssl"] = false
	}

	return settings
}
