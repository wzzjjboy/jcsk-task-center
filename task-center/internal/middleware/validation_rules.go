package middleware

import (
	"net/http"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"task-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

// TaskValidationRules 任务相关的验证规则
type TaskValidationRules struct {
	validator *Validator
	mode      string // 运行模式：prod, dev, test
}

// NewTaskValidationRules 创建任务验证规则
func NewTaskValidationRules() *TaskValidationRules {
	return &TaskValidationRules{
		validator: NewValidator(),
		mode:      "prod", // 默认生产模式
	}
}

// NewTaskValidationRulesWithMode 创建指定模式的任务验证规则
func NewTaskValidationRulesWithMode(mode string) *TaskValidationRules {
	return &TaskValidationRules{
		validator: NewValidator(),
		mode:      mode,
	}
}

// ValidateCreateTaskRequest 验证创建任务请求
func (v *TaskValidationRules) ValidateCreateTaskRequest(req *types.CreateTaskRequest) ValidationErrors {
	var errors ValidationErrors

	// 验证回调URL
	if req.CallbackUrl == "" {
		errors = append(errors, ValidationError{
			Field:   "callback_url",
			Message: "callback URL is required",
		})
	} else if err := v.validateCallbackURL(req.CallbackUrl); err != nil {
		errors = append(errors, *err)
	}

	// 验证载荷数据
	if req.Payload != "" {
		if err := v.validatePayload(req.Payload); err != nil {
			errors = append(errors, *err)
		}
	}

	// 验证重试间隔
	if len(req.RetryIntervals) > 0 {
		if err := v.validateRetryIntervals(req.RetryIntervals); err != nil {
			errors = append(errors, err...)
		}
	}

	// 验证重试间隔数量（间接验证最大重试次数）
	if len(req.RetryIntervals) > 10 {
		errors = append(errors, ValidationError{
			Field:   "retry_intervals",
			Message: "maximum 10 retry intervals allowed (max retries = 10)",
		})
	}

	// 验证超时时间
	if req.Timeout != "" {
		if err := v.validateTimeout(req.Timeout); err != nil {
			errors = append(errors, *err)
		}
	}

	// 验证执行时间
	if req.ExecuteAt != "" {
		if err := v.validateExecuteAt(req.ExecuteAt); err != nil {
			errors = append(errors, *err)
		}
	}

	// 验证描述长度
	if len(req.Description) > 500 {
		errors = append(errors, ValidationError{
			Field:   "description",
			Message: "description must be less than 500 characters",
			Value:   req.Description,
		})
	}

	return errors
}

// ValidateListTasksRequest 验证任务列表请求
func (v *TaskValidationRules) ValidateListTasksRequest(req *types.ListTasksRequest) ValidationErrors {
	var errors ValidationErrors

	// 验证分页参数
	if req.Page < 1 {
		errors = append(errors, ValidationError{
			Field:   "page",
			Message: "page must be greater than 0",
			Value:   strconv.FormatInt(req.Page, 10),
		})
	}

	if req.Size < 1 || req.Size > 100 {
		errors = append(errors, ValidationError{
			Field:   "size",
			Message: "size must be between 1 and 100",
			Value:   strconv.FormatInt(req.Size, 10),
		})
	}

	// 验证状态过滤
	if req.Status != "" {
		validStatuses := []string{"pending", "running", "completed", "failed", "cancelled"}
		if !contains(validStatuses, req.Status) {
			errors = append(errors, ValidationError{
				Field:   "status",
				Message: "status must be one of: " + strings.Join(validStatuses, ", "),
				Value:   req.Status,
			})
		}
	}

	// 验证时间过滤
	if req.StartTime != "" {
		if err := v.validateTimeFormat(req.StartTime, "start_time"); err != nil {
			errors = append(errors, *err)
		}
	}

	if req.EndTime != "" {
		if err := v.validateTimeFormat(req.EndTime, "end_time"); err != nil {
			errors = append(errors, *err)
		}
	}

	// 验证时间范围
	if req.StartTime != "" && req.EndTime != "" {
		startTime, err1 := time.Parse(time.RFC3339, req.StartTime)
		endTime, err2 := time.Parse(time.RFC3339, req.EndTime)

		if err1 == nil && err2 == nil && startTime.After(endTime) {
			errors = append(errors, ValidationError{
				Field:   "time_range",
				Message: "start_time must be before end_time",
			})
		}
	}

	return errors
}

// validateCallbackURL 验证回调URL
func (v *TaskValidationRules) validateCallbackURL(url string) *ValidationError {
	// URL格式验证
	urlRegex := regexp.MustCompile(`^https?://[^\s/$.?#].[^\s]*$`)
	if !urlRegex.MatchString(url) {
		return &ValidationError{
			Field:   "callback_url",
			Message: "invalid URL format",
			Value:   url,
		}
	}

	// URL长度验证
	if len(url) > 2048 {
		return &ValidationError{
			Field:   "callback_url",
			Message: "URL must be less than 2048 characters",
			Value:   url,
		}
	}

	// 禁止本地地址（仅在生产环境）
	if v.mode == "prod" {
		localPatterns := []string{
			"localhost",
			"127.0.0.1",
			"0.0.0.0",
			"::1",
			"10.",
			"172.16.",
			"172.17.",
			"172.18.",
			"172.19.",
			"172.20.",
			"172.21.",
			"172.22.",
			"172.23.",
			"172.24.",
			"172.25.",
			"172.26.",
			"172.27.",
			"172.28.",
			"172.29.",
			"172.30.",
			"172.31.",
			"192.168.",
		}

		urlLower := strings.ToLower(url)
		for _, pattern := range localPatterns {
			if strings.Contains(urlLower, pattern) {
				return &ValidationError{
					Field:   "callback_url",
					Message: "local and private IP addresses are not allowed",
					Value:   url,
				}
			}
		}
	}

	return nil
}

// validatePayload 验证载荷数据
func (v *TaskValidationRules) validatePayload(payload string) *ValidationError {
	// 载荷大小验证
	if len(payload) > 1024*1024 { // 1MB
		return &ValidationError{
			Field:   "payload",
			Message: "payload must be less than 1MB",
		}
	}

	// JSON格式验证（如果不为空）
	if payload != "" {
		if err := v.validator.validateJSON("payload", reflect.ValueOf(payload)); err != nil {
			return err
		}
	}

	return nil
}

// validateRetryIntervals 验证重试间隔
func (v *TaskValidationRules) validateRetryIntervals(intervals []string) ValidationErrors {
	var errors ValidationErrors

	if len(intervals) > 10 {
		errors = append(errors, ValidationError{
			Field:   "retry_intervals",
			Message: "maximum 10 retry intervals allowed",
		})
		return errors
	}

	for i, interval := range intervals {
		if _, err := time.ParseDuration(interval); err != nil {
			errors = append(errors, ValidationError{
				Field:   "retry_intervals",
				Message: "invalid duration format at index " + strconv.Itoa(i) + " (e.g., 1s, 2m, 3h)",
				Value:   interval,
			})
		} else {
			// 验证间隔范围
			duration, _ := time.ParseDuration(interval)
			if duration < time.Second {
				errors = append(errors, ValidationError{
					Field:   "retry_intervals",
					Message: "retry interval must be at least 1 second at index " + strconv.Itoa(i),
					Value:   interval,
				})
			}
			if duration > 24*time.Hour {
				errors = append(errors, ValidationError{
					Field:   "retry_intervals",
					Message: "retry interval must be less than 24 hours at index " + strconv.Itoa(i),
					Value:   interval,
				})
			}
		}
	}

	return errors
}

// validateTimeout 验证超时时间
func (v *TaskValidationRules) validateTimeout(timeout string) *ValidationError {
	// 解析超时时间
	if strings.HasSuffix(timeout, "ms") {
		// 毫秒格式
		msStr := strings.TrimSuffix(timeout, "ms")
		ms, err := strconv.Atoi(msStr)
		if err != nil {
			return &ValidationError{
				Field:   "timeout",
				Message: "invalid timeout format (e.g., 30000ms, 30s)",
				Value:   timeout,
			}
		}
		if ms < 1000 || ms > 300000 { // 1秒到5分钟
			return &ValidationError{
				Field:   "timeout",
				Message: "timeout must be between 1000ms and 300000ms",
				Value:   timeout,
			}
		}
	} else {
		// Duration格式
		duration, err := time.ParseDuration(timeout)
		if err != nil {
			return &ValidationError{
				Field:   "timeout",
				Message: "invalid timeout format (e.g., 30s, 5m)",
				Value:   timeout,
			}
		}
		if duration < time.Second || duration > 5*time.Minute {
			return &ValidationError{
				Field:   "timeout",
				Message: "timeout must be between 1s and 5m",
				Value:   timeout,
			}
		}
	}

	return nil
}

// validateExecuteAt 验证执行时间
func (v *TaskValidationRules) validateExecuteAt(executeAt string) *ValidationError {
	executeTime, err := time.Parse(time.RFC3339, executeAt)
	if err != nil {
		return &ValidationError{
			Field:   "execute_at",
			Message: "invalid time format, use RFC3339 (e.g., 2023-01-01T12:00:00Z)",
			Value:   executeAt,
		}
	}

	// 不能是过去的时间
	if executeTime.Before(time.Now()) {
		return &ValidationError{
			Field:   "execute_at",
			Message: "execution time cannot be in the past",
			Value:   executeAt,
		}
	}

	// 不能超过1年
	if executeTime.After(time.Now().AddDate(1, 0, 0)) {
		return &ValidationError{
			Field:   "execute_at",
			Message: "execution time cannot be more than 1 year in the future",
			Value:   executeAt,
		}
	}

	return nil
}

// validateTimeFormat 验证时间格式
func (v *TaskValidationRules) validateTimeFormat(timeStr, fieldName string) *ValidationError {
	if _, err := time.Parse(time.RFC3339, timeStr); err != nil {
		return &ValidationError{
			Field:   fieldName,
			Message: "invalid time format, use RFC3339 (e.g., 2023-01-01T12:00:00Z)",
			Value:   timeStr,
		}
	}
	return nil
}

// contains 检查字符串是否在切片中
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// ValidateTaskID 验证任务ID格式
func ValidateTaskID(taskID string) *ValidationError {
	if taskID == "" {
		return &ValidationError{
			Field:   "task_id",
			Message: "task ID is required",
		}
	}

	// UUID格式验证
	uuidRegex := regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	if !uuidRegex.MatchString(taskID) {
		return &ValidationError{
			Field:   "task_id",
			Message: "invalid task ID format (must be UUID)",
			Value:   taskID,
		}
	}

	return nil
}

// CreateValidationMiddleware 创建验证中间件
func CreateValidationMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 记录请求开始时间
			start := time.Now()

			// 设置请求ID
			requestID := r.Header.Get("X-Request-ID")
			if requestID == "" {
				requestID = generateRequestID()
				r.Header.Set("X-Request-ID", requestID)
			}

			// 记录请求日志
			logx.Infof("Request started: %s %s, request_id: %s", r.Method, r.URL.Path, requestID)

			// 执行下一个处理器
			next.ServeHTTP(w, r)

			// 记录请求完成日志
			duration := time.Since(start)
			logx.Infof("Request completed: %s %s, duration: %v, request_id: %s",
				r.Method, r.URL.Path, duration, requestID)
		})
	}
}
