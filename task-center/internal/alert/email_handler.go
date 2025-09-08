package alert

import (
	"context"
	"fmt"
	"net/smtp"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// EmailConfig 邮件配置
type EmailConfig struct {
	SMTPHost     string   `json:"smtp_host"`
	SMTPPort     int      `json:"smtp_port"`
	Username     string   `json:"username"`
	Password     string   `json:"password"`
	From         string   `json:"from"`
	To           []string `json:"to"`
	Subject      string   `json:"subject"`
	EnableTLS    bool     `json:"enable_tls"`
	Timeout      int      `json:"timeout"` // 超时时间（秒）
}

// EmailHandler 邮件告警处理器
type EmailHandler struct {
	config    *EmailConfig
	available bool
}

// NewEmailHandler 创建邮件告警处理器
func NewEmailHandler(config *EmailConfig) *EmailHandler {
	handler := &EmailHandler{
		config:    config,
		available: true,
	}

	// 验证配置
	if err := handler.validateConfig(); err != nil {
		logx.Errorf("Email handler configuration invalid: %v", err)
		handler.available = false
	}

	return handler
}

// Handle 处理告警
func (h *EmailHandler) Handle(ctx context.Context, alert *Alert) error {
	if !h.available {
		return fmt.Errorf("email handler is not available")
	}

	// 构建邮件内容
	subject := h.buildSubject(alert)
	body := h.buildBody(alert)

	// 发送邮件
	return h.sendEmail(subject, body)
}

// Name 获取处理器名称
func (h *EmailHandler) Name() string {
	return "email"
}

// IsAvailable 检查处理器是否可用
func (h *EmailHandler) IsAvailable() bool {
	return h.available
}

// validateConfig 验证配置
func (h *EmailHandler) validateConfig() error {
	if h.config.SMTPHost == "" {
		return fmt.Errorf("SMTP host is required")
	}
	if h.config.SMTPPort <= 0 {
		return fmt.Errorf("SMTP port must be positive")
	}
	if h.config.Username == "" {
		return fmt.Errorf("username is required")
	}
	if h.config.Password == "" {
		return fmt.Errorf("password is required")
	}
	if h.config.From == "" {
		return fmt.Errorf("from address is required")
	}
	if len(h.config.To) == 0 {
		return fmt.Errorf("at least one recipient is required")
	}
	if h.config.Timeout <= 0 {
		h.config.Timeout = 30 // 默认30秒超时
	}
	return nil
}

// buildSubject 构建邮件主题
func (h *EmailHandler) buildSubject(alert *Alert) string {
	if h.config.Subject != "" {
		return fmt.Sprintf("%s - %s", h.config.Subject, alert.Title)
	}
	
	levelPrefix := ""
	switch alert.Level {
	case AlertLevelCritical:
		levelPrefix = "[CRITICAL]"
	case AlertLevelError:
		levelPrefix = "[ERROR]"
	case AlertLevelWarning:
		levelPrefix = "[WARNING]"
	case AlertLevelInfo:
		levelPrefix = "[INFO]"
	}
	
	return fmt.Sprintf("%s %s - %s", levelPrefix, alert.Source, alert.Title)
}

// buildBody 构建邮件正文
func (h *EmailHandler) buildBody(alert *Alert) string {
	var body strings.Builder
	
	body.WriteString(fmt.Sprintf("告警详情:\n\n"))
	body.WriteString(fmt.Sprintf("告警ID: %s\n", alert.ID))
	body.WriteString(fmt.Sprintf("告警类型: %s\n", alert.Type))
	body.WriteString(fmt.Sprintf("告警级别: %s\n", alert.Level))
	body.WriteString(fmt.Sprintf("告警标题: %s\n", alert.Title))
	body.WriteString(fmt.Sprintf("告警消息: %s\n", alert.Message))
	body.WriteString(fmt.Sprintf("告警来源: %s\n", alert.Source))
	body.WriteString(fmt.Sprintf("告警时间: %s\n", alert.Timestamp.Format("2006-01-02 15:04:05")))
	
	if len(alert.Labels) > 0 {
		body.WriteString("\n标签信息:\n")
		for key, value := range alert.Labels {
			body.WriteString(fmt.Sprintf("  %s: %s\n", key, value))
		}
	}
	
	if len(alert.Annotations) > 0 {
		body.WriteString("\n注释信息:\n")
		for key, value := range alert.Annotations {
			body.WriteString(fmt.Sprintf("  %s: %s\n", key, value))
		}
	}
	
	body.WriteString("\n---\n")
	body.WriteString("此邮件由回调任务系统自动发送，请勿回复。\n")
	
	return body.String()
}

// sendEmail 发送邮件
func (h *EmailHandler) sendEmail(subject, body string) error {
	// 构建邮件头
	headers := make(map[string]string)
	headers["From"] = h.config.From
	headers["To"] = strings.Join(h.config.To, ",")
	headers["Subject"] = subject
	headers["MIME-Version"] = "1.0"
	headers["Content-Type"] = "text/plain; charset=UTF-8"
	headers["Date"] = time.Now().Format(time.RFC1123Z)
	
	// 构建完整邮件内容
	message := ""
	for key, value := range headers {
		message += fmt.Sprintf("%s: %s\r\n", key, value)
	}
	message += "\r\n" + body
	
	// SMTP认证
	auth := smtp.PlainAuth("", h.config.Username, h.config.Password, h.config.SMTPHost)
	
	// 发送邮件
	addr := fmt.Sprintf("%s:%d", h.config.SMTPHost, h.config.SMTPPort)
	
	// 设置超时
	timeout := time.Duration(h.config.Timeout) * time.Second
	
	// 创建带超时的上下文
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	
	// 使用goroutine发送邮件以支持超时
	errChan := make(chan error, 1)
	go func() {
		err := smtp.SendMail(addr, auth, h.config.From, h.config.To, []byte(message))
		errChan <- err
	}()
	
	// 等待发送完成或超时
	select {
	case err := <-errChan:
		if err != nil {
			return fmt.Errorf("failed to send email: %w", err)
		}
		logx.Infof("Email sent successfully to %v", h.config.To)
		return nil
	case <-ctx.Done():
		return fmt.Errorf("email sending timeout after %d seconds", h.config.Timeout)
	}
}

// TestConnection 测试邮件连接
func (h *EmailHandler) TestConnection() error {
	if !h.available {
		return fmt.Errorf("email handler is not available")
	}
	
	// 创建测试告警
	testAlert := &Alert{
		ID:        "test_alert",
		Type:      AlertTypeSystemResource,
		Level:     AlertLevelInfo,
		Title:     "邮件连接测试",
		Message:   "这是一条测试邮件，用于验证邮件告警功能是否正常工作。",
		Timestamp: time.Now(),
		Source:    "callback-task-system",
		Labels:    map[string]string{"test": "true"},
	}
	
	return h.Handle(context.Background(), testAlert)
}

// UpdateConfig 更新配置
func (h *EmailHandler) UpdateConfig(config *EmailConfig) error {
	h.config = config
	
	// 重新验证配置
	if err := h.validateConfig(); err != nil {
		h.available = false
		return err
	}
	
	h.available = true
	return nil
}

// GetConfig 获取配置（隐藏敏感信息）
func (h *EmailHandler) GetConfig() map[string]interface{} {
	return map[string]interface{}{
		"smtp_host":  h.config.SMTPHost,
		"smtp_port":  h.config.SMTPPort,
		"username":   h.config.Username,
		"from":       h.config.From,
		"to":         h.config.To,
		"subject":    h.config.Subject,
		"enable_tls": h.config.EnableTLS,
		"timeout":    h.config.Timeout,
		"available":  h.available,
	}
}
