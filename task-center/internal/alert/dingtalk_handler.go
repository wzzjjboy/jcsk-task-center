package alert

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// DingTalkConfig 钉钉配置
type DingTalkConfig struct {
	WebhookURL string `json:"webhook_url"`
	Secret     string `json:"secret"`
	AtMobiles  []string `json:"at_mobiles"`  // @指定手机号
	AtUserIds  []string `json:"at_user_ids"` // @指定用户ID
	IsAtAll    bool     `json:"is_at_all"`   // @所有人
	Timeout    int      `json:"timeout"`     // 超时时间（秒）
}

// DingTalkHandler 钉钉告警处理器
type DingTalkHandler struct {
	config    *DingTalkConfig
	client    *http.Client
	available bool
}

// DingTalkMessage 钉钉消息结构
type DingTalkMessage struct {
	MsgType  string                 `json:"msgtype"`
	Text     *DingTalkText          `json:"text,omitempty"`
	Markdown *DingTalkMarkdown      `json:"markdown,omitempty"`
	At       *DingTalkAt            `json:"at,omitempty"`
}

// DingTalkText 文本消息
type DingTalkText struct {
	Content string `json:"content"`
}

// DingTalkMarkdown Markdown消息
type DingTalkMarkdown struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

// DingTalkAt @信息
type DingTalkAt struct {
	AtMobiles []string `json:"atMobiles,omitempty"`
	AtUserIds []string `json:"atUserIds,omitempty"`
	IsAtAll   bool     `json:"isAtAll,omitempty"`
}

// DingTalkResponse 钉钉响应
type DingTalkResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

// NewDingTalkHandler 创建钉钉告警处理器
func NewDingTalkHandler(config *DingTalkConfig) *DingTalkHandler {
	timeout := 30 * time.Second
	if config.Timeout > 0 {
		timeout = time.Duration(config.Timeout) * time.Second
	}

	handler := &DingTalkHandler{
		config: config,
		client: &http.Client{
			Timeout: timeout,
		},
		available: true,
	}

	// 验证配置
	if err := handler.validateConfig(); err != nil {
		logx.Errorf("DingTalk handler configuration invalid: %v", err)
		handler.available = false
	}

	return handler
}

// Handle 处理告警
func (h *DingTalkHandler) Handle(ctx context.Context, alert *Alert) error {
	if !h.available {
		return fmt.Errorf("dingtalk handler is not available")
	}

	// 构建钉钉消息
	message := h.buildMessage(alert)

	// 发送消息
	return h.sendMessage(ctx, message)
}

// Name 获取处理器名称
func (h *DingTalkHandler) Name() string {
	return "dingtalk"
}

// IsAvailable 检查处理器是否可用
func (h *DingTalkHandler) IsAvailable() bool {
	return h.available
}

// validateConfig 验证配置
func (h *DingTalkHandler) validateConfig() error {
	if h.config.WebhookURL == "" {
		return fmt.Errorf("webhook URL is required")
	}
	if h.config.Timeout <= 0 {
		h.config.Timeout = 30 // 默认30秒超时
	}
	return nil
}

// buildMessage 构建钉钉消息
func (h *DingTalkHandler) buildMessage(alert *Alert) *DingTalkMessage {
	// 构建Markdown格式的消息
	title := fmt.Sprintf("告警通知 - %s", alert.Title)
	
	var content bytes.Buffer
	content.WriteString(fmt.Sprintf("## %s\n\n", title))
	
	// 告警级别用不同颜色标识
	levelColor := ""
	switch alert.Level {
	case AlertLevelCritical:
		levelColor = "🔴"
	case AlertLevelError:
		levelColor = "🟠"
	case AlertLevelWarning:
		levelColor = "🟡"
	case AlertLevelInfo:
		levelColor = "🔵"
	}
	
	content.WriteString(fmt.Sprintf("**告警级别**: %s %s\n\n", levelColor, alert.Level))
	content.WriteString(fmt.Sprintf("**告警类型**: %s\n\n", alert.Type))
	content.WriteString(fmt.Sprintf("**告警消息**: %s\n\n", alert.Message))
	content.WriteString(fmt.Sprintf("**告警来源**: %s\n\n", alert.Source))
	content.WriteString(fmt.Sprintf("**告警时间**: %s\n\n", alert.Timestamp.Format("2006-01-02 15:04:05")))
	
	if len(alert.Labels) > 0 {
		content.WriteString("**标签信息**:\n\n")
		for key, value := range alert.Labels {
			content.WriteString(fmt.Sprintf("- %s: %s\n", key, value))
		}
		content.WriteString("\n")
	}
	
	if len(alert.Annotations) > 0 {
		content.WriteString("**注释信息**:\n\n")
		for key, value := range alert.Annotations {
			content.WriteString(fmt.Sprintf("- %s: %s\n", key, value))
		}
		content.WriteString("\n")
	}
	
	content.WriteString("---\n")
	content.WriteString("*此消息由回调任务系统自动发送*")

	message := &DingTalkMessage{
		MsgType: "markdown",
		Markdown: &DingTalkMarkdown{
			Title: title,
			Text:  content.String(),
		},
	}

	// 添加@信息
	if len(h.config.AtMobiles) > 0 || len(h.config.AtUserIds) > 0 || h.config.IsAtAll {
		message.At = &DingTalkAt{
			AtMobiles: h.config.AtMobiles,
			AtUserIds: h.config.AtUserIds,
			IsAtAll:   h.config.IsAtAll,
		}
	}

	return message
}

// sendMessage 发送消息
func (h *DingTalkHandler) sendMessage(ctx context.Context, message *DingTalkMessage) error {
	// 序列化消息
	messageBytes, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	// 构建请求URL（包含签名）
	requestURL, err := h.buildRequestURL()
	if err != nil {
		return fmt.Errorf("failed to build request URL: %w", err)
	}

	// 创建HTTP请求
	req, err := http.NewRequestWithContext(ctx, "POST", requestURL, bytes.NewBuffer(messageBytes))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// 发送请求
	resp, err := h.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var dingResp DingTalkResponse
	if err := json.Unmarshal(respBody, &dingResp); err != nil {
		return fmt.Errorf("failed to unmarshal response: %w", err)
	}

	// 检查响应状态
	if dingResp.ErrCode != 0 {
		return fmt.Errorf("dingtalk API error: code=%d, msg=%s", dingResp.ErrCode, dingResp.ErrMsg)
	}

	logx.Infof("DingTalk message sent successfully")
	return nil
}

// buildRequestURL 构建请求URL（包含签名）
func (h *DingTalkHandler) buildRequestURL() (string, error) {
	if h.config.Secret == "" {
		return h.config.WebhookURL, nil
	}

	// 生成时间戳
	timestamp := time.Now().UnixMilli()
	
	// 构建签名字符串
	stringToSign := fmt.Sprintf("%d\n%s", timestamp, h.config.Secret)
	
	// 计算HMAC-SHA256签名
	mac := hmac.New(sha256.New, []byte(h.config.Secret))
	mac.Write([]byte(stringToSign))
	signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	
	// 构建完整URL
	u, err := url.Parse(h.config.WebhookURL)
	if err != nil {
		return "", fmt.Errorf("invalid webhook URL: %w", err)
	}
	
	query := u.Query()
	query.Set("timestamp", strconv.FormatInt(timestamp, 10))
	query.Set("sign", signature)
	u.RawQuery = query.Encode()
	
	return u.String(), nil
}

// TestConnection 测试钉钉连接
func (h *DingTalkHandler) TestConnection() error {
	if !h.available {
		return fmt.Errorf("dingtalk handler is not available")
	}
	
	// 创建测试告警
	testAlert := &Alert{
		ID:        "test_alert",
		Type:      AlertTypeSystemResource,
		Level:     AlertLevelInfo,
		Title:     "钉钉连接测试",
		Message:   "这是一条测试消息，用于验证钉钉告警功能是否正常工作。",
		Timestamp: time.Now(),
		Source:    "callback-task-system",
		Labels:    map[string]string{"test": "true"},
	}
	
	return h.Handle(context.Background(), testAlert)
}

// UpdateConfig 更新配置
func (h *DingTalkHandler) UpdateConfig(config *DingTalkConfig) error {
	h.config = config
	
	// 重新验证配置
	if err := h.validateConfig(); err != nil {
		h.available = false
		return err
	}
	
	// 更新HTTP客户端超时
	timeout := 30 * time.Second
	if config.Timeout > 0 {
		timeout = time.Duration(config.Timeout) * time.Second
	}
	h.client.Timeout = timeout
	
	h.available = true
	return nil
}

// GetConfig 获取配置（隐藏敏感信息）
func (h *DingTalkHandler) GetConfig() map[string]interface{} {
	return map[string]interface{}{
		"webhook_url": h.maskWebhookURL(),
		"has_secret":  h.config.Secret != "",
		"at_mobiles":  h.config.AtMobiles,
		"at_user_ids": h.config.AtUserIds,
		"is_at_all":   h.config.IsAtAll,
		"timeout":     h.config.Timeout,
		"available":   h.available,
	}
}

// maskWebhookURL 隐藏WebhookURL中的敏感信息
func (h *DingTalkHandler) maskWebhookURL() string {
	if h.config.WebhookURL == "" {
		return ""
	}
	
	u, err := url.Parse(h.config.WebhookURL)
	if err != nil {
		return "invalid_url"
	}
	
	// 只显示主机名和路径的前缀
	return fmt.Sprintf("%s://%s/robot/send/***", u.Scheme, u.Host)
}
