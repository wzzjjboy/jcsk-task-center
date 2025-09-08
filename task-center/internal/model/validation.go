package model

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// ValidationError 验证错误
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Value   interface{} `json:"value,omitempty"`
}

func (ve ValidationError) Error() string {
	return fmt.Sprintf("validation failed for field '%s': %s", ve.Field, ve.Message)
}

// ValidationErrors 验证错误集合
type ValidationErrors []ValidationError

func (ves ValidationErrors) Error() string {
	if len(ves) == 0 {
		return ""
	}
	
	var messages []string
	for _, ve := range ves {
		messages = append(messages, ve.Error())
	}
	return strings.Join(messages, "; ")
}

// HasErrors 检查是否有错误
func (ves ValidationErrors) HasErrors() bool {
	return len(ves) > 0
}

// Add 添加验证错误
func (ves *ValidationErrors) Add(field, message string, value interface{}) {
	*ves = append(*ves, ValidationError{
		Field:   field,
		Message: message,
		Value:   value,
	})
}

// ValidateURL 验证URL格式
func ValidateURL(urlStr string) error {
	if urlStr == "" {
		return fmt.Errorf("URL cannot be empty")
	}
	
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return fmt.Errorf("invalid URL format: %w", err)
	}
	
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("URL scheme must be http or https")
	}
	
	if parsedURL.Host == "" {
		return fmt.Errorf("URL must have a host")
	}
	
	return nil
}

// ValidateHTTPMethod 验证HTTP方法
func ValidateHTTPMethod(method string) error {
	validMethods := []string{"POST", "PUT", "PATCH"}
	
	method = strings.ToUpper(method)
	for _, validMethod := range validMethods {
		if method == validMethod {
			return nil
		}
	}
	
	return fmt.Errorf("invalid HTTP method: %s, must be one of %v", method, validMethods)
}

// ValidateTimeout 验证超时时间
func ValidateTimeout(timeout int64) error {
	if timeout < 1000 {
		return fmt.Errorf("timeout must be at least 1 second (1000ms)")
	}
	
	if timeout > 300000 {
		return fmt.Errorf("timeout must be at most 5 minutes (300000ms)")
	}
	
	return nil
}

// ValidatePriority 验证优先级
func ValidatePriority(priority int8) error {
	if priority < 1 || priority > 10 {
		return fmt.Errorf("priority must be between 1 and 10")
	}
	return nil
}

// ValidateRetryIntervals 验证重试间隔
func ValidateRetryIntervals(intervals []string) error {
	if len(intervals) > 10 {
		return fmt.Errorf("too many retry intervals, maximum is 10")
	}
	
	for i, interval := range intervals {
		duration, err := time.ParseDuration(interval)
		if err != nil {
			return fmt.Errorf("invalid duration format at index %d: %s", i, interval)
		}
		
		if duration < time.Second {
			return fmt.Errorf("retry interval at index %d is too short, minimum is 1 second", i)
		}
		
		if duration > 24*time.Hour {
			return fmt.Errorf("retry interval at index %d is too long, maximum is 24 hours", i)
		}
	}
	
	return nil
}

// ValidateBusinessID 验证业务ID
func ValidateBusinessID(businessID string) error {
	if businessID == "" {
		return nil // 业务ID是可选的
	}
	
	if len(businessID) > 128 {
		return fmt.Errorf("business ID is too long, maximum is 128 characters")
	}
	
	// 只允许字母、数字、下划线和连字符
	matched, err := regexp.MatchString(`^[a-zA-Z0-9_-]+$`, businessID)
	if err != nil {
		return fmt.Errorf("failed to validate business ID: %w", err)
	}
	
	if !matched {
		return fmt.Errorf("business ID can only contain letters, numbers, underscores and hyphens")
	}
	
	return nil
}

// ValidateDescription 验证描述
func ValidateDescription(description string) error {
	if len(description) > 500 {
		return fmt.Errorf("description is too long, maximum is 500 characters")
	}
	return nil
}

// ValidateTaskID 验证任务ID
func ValidateTaskID(taskID string) error {
	if taskID == "" {
		return fmt.Errorf("task ID cannot be empty")
	}
	
	if len(taskID) > 64 {
		return fmt.Errorf("task ID is too long, maximum is 64 characters")
	}
	
	// 任务ID应该是UUID格式或者其他有效格式
	matched, err := regexp.MatchString(`^[a-zA-Z0-9_-]+$`, taskID)
	if err != nil {
		return fmt.Errorf("failed to validate task ID: %w", err)
	}
	
	if !matched {
		return fmt.Errorf("task ID can only contain letters, numbers, underscores and hyphens")
	}
	
	return nil
}

// ValidateExecuteAt 验证执行时间
func ValidateExecuteAt(executeAt *time.Time) error {
	if executeAt == nil {
		return nil // 执行时间是可选的
	}
	
	now := time.Now()
	if executeAt.Before(now.Add(-time.Minute)) {
		return fmt.Errorf("execute time cannot be in the past")
	}
	
	// 不能超过1年后
	if executeAt.After(now.Add(365 * 24 * time.Hour)) {
		return fmt.Errorf("execute time cannot be more than 1 year in the future")
	}
	
	return nil
}

// ValidateTaskForCreation 验证任务创建时的数据
func ValidateTaskForCreation(task *Task) ValidationErrors {
	var errors ValidationErrors
	
	// 验证回调URL
	if err := ValidateURL(task.CallbackURL); err != nil {
		errors.Add("callback_url", err.Error(), task.CallbackURL)
	}
	
	// 验证HTTP方法
	if err := ValidateHTTPMethod(task.HTTPMethod); err != nil {
		errors.Add("http_method", err.Error(), task.HTTPMethod)
	}
	
	// 验证超时时间
	if err := ValidateTimeout(task.Timeout); err != nil {
		errors.Add("timeout", err.Error(), task.Timeout)
	}
	
	// 验证优先级
	if err := ValidatePriority(task.Priority); err != nil {
		errors.Add("priority", err.Error(), task.Priority)
	}
	
	// 验证重试间隔
	retryIntervalStrs := task.RetryIntervals.ToStringSlice()
	if err := ValidateRetryIntervals(retryIntervalStrs); err != nil {
		errors.Add("retry_intervals", err.Error(), retryIntervalStrs)
	}
	
	// 验证业务ID
	if err := ValidateBusinessID(task.BusinessID); err != nil {
		errors.Add("business_id", err.Error(), task.BusinessID)
	}
	
	// 验证描述
	if err := ValidateDescription(task.Description); err != nil {
		errors.Add("description", err.Error(), task.Description)
	}
	
	// 验证执行时间
	if err := ValidateExecuteAt(task.ExecuteAt); err != nil {
		errors.Add("execute_at", err.Error(), task.ExecuteAt)
	}
	
	return errors
}
