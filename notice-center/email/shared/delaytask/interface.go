package delaytask

import (
	"context"
	"time"
)

// DelayTaskService 延时任务服务接口
type DelayTaskService interface {
	// CreateTask 创建延时任务
	CreateTask(ctx context.Context, req *CreateTaskRequest) (*CreateTaskResponse, error)
	
	// CancelTask 取消延时任务
	CancelTask(ctx context.Context, taskID string) (*CancelTaskResponse, error)
	
	// QueryTask 查询延时任务状态
	QueryTask(ctx context.Context, taskID string) (*QueryTaskResponse, error)
	
	// HealthCheck 健康检查
	HealthCheck(ctx context.Context) error
}

// EmailTaskData 邮件任务数据
type EmailTaskData struct {
	TaskID      string    `json:"task_id"`
	To          []string  `json:"to"`
	Cc          []string  `json:"cc,omitempty"`
	Bcc         []string  `json:"bcc,omitempty"`
	Subject     string    `json:"subject"`
	Content     string    `json:"content"`
	ContentType string    `json:"content_type"`
	Priority    int       `json:"priority"`
	Platform    string    `json:"platform,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreateEmailTask 创建邮件延时任务的便捷方法
func CreateEmailTask(service DelayTaskService, ctx context.Context, taskID string, delayTime time.Duration, callbackURL string, emailData *EmailTaskData) (*CreateTaskResponse, error) {
	data := map[string]interface{}{
		"task_id":      emailData.TaskID,
		"to":           emailData.To,
		"cc":           emailData.Cc,
		"bcc":          emailData.Bcc,
		"subject":      emailData.Subject,
		"content":      emailData.Content,
		"content_type": emailData.ContentType,
		"priority":     emailData.Priority,
		"platform":     emailData.Platform,
		"created_at":   emailData.CreatedAt,
	}
	
	req := &CreateTaskRequest{
		TaskID:      taskID,
		DelayTime:   delayTime,
		CallbackURL: callbackURL,
		Data:        data,
		MaxRetries:  3,
		RetryDelay:  5 * time.Minute,
	}
	
	return service.CreateTask(ctx, req)
}

// ParseEmailTaskData 从延时任务数据中解析邮件任务数据
func ParseEmailTaskData(data map[string]interface{}) (*EmailTaskData, error) {
	emailData := &EmailTaskData{}
	
	if taskID, ok := data["task_id"].(string); ok {
		emailData.TaskID = taskID
	}
	
	if to, ok := data["to"].([]interface{}); ok {
		emailData.To = make([]string, len(to))
		for i, v := range to {
			if s, ok := v.(string); ok {
				emailData.To[i] = s
			}
		}
	}
	
	if cc, ok := data["cc"].([]interface{}); ok {
		emailData.Cc = make([]string, len(cc))
		for i, v := range cc {
			if s, ok := v.(string); ok {
				emailData.Cc[i] = s
			}
		}
	}
	
	if bcc, ok := data["bcc"].([]interface{}); ok {
		emailData.Bcc = make([]string, len(bcc))
		for i, v := range bcc {
			if s, ok := v.(string); ok {
				emailData.Bcc[i] = s
			}
		}
	}
	
	if subject, ok := data["subject"].(string); ok {
		emailData.Subject = subject
	}
	
	if content, ok := data["content"].(string); ok {
		emailData.Content = content
	}
	
	if contentType, ok := data["content_type"].(string); ok {
		emailData.ContentType = contentType
	}
	
	if priority, ok := data["priority"].(float64); ok {
		emailData.Priority = int(priority)
	}
	
	if platform, ok := data["platform"].(string); ok {
		emailData.Platform = platform
	}
	
	if createdAtStr, ok := data["created_at"].(string); ok {
		if createdAt, err := time.Parse(time.RFC3339, createdAtStr); err == nil {
			emailData.CreatedAt = createdAt
		}
	}
	
	return emailData, nil
}
