package errors

import (
	"fmt"
	"net/http"
)

// ErrorCode 错误码类型
type ErrorCode int

const (
	// 通用错误码
	ErrCodeSuccess         ErrorCode = 0
	ErrCodeInternalError   ErrorCode = 500
	ErrCodeInvalidParam    ErrorCode = 400
	ErrCodeUnauthorized    ErrorCode = 401
	ErrCodeForbidden       ErrorCode = 403
	ErrCodeNotFound        ErrorCode = 404
	ErrCodeConflict        ErrorCode = 409
	ErrCodeTooManyRequests ErrorCode = 429

	// 业务错误码
	ErrCodeTopicNotFound      ErrorCode = 1001
	ErrCodeTopicAlreadyExists ErrorCode = 1002
	ErrCodeTopicInactive      ErrorCode = 1003
	ErrCodeTopicNameInvalid   ErrorCode = 1004
	ErrCodeTopicDriverInvalid ErrorCode = 1005

	ErrCodeConsumerNotFound        ErrorCode = 1101
	ErrCodeConsumerAlreadyExists   ErrorCode = 1102
	ErrCodeConsumerInactive        ErrorCode = 1103
	ErrCodeConsumerAlreadyRunning  ErrorCode = 1104
	ErrCodeConsumerCallbackInvalid ErrorCode = 1105
	ErrCodeConsumerTimeoutInvalid  ErrorCode = 1106

	ErrCodeMessagePublishFailed  ErrorCode = 1201
	ErrCodeMessageNotFound       ErrorCode = 1202
	ErrCodeMessageProcessFailed  ErrorCode = 1203
	ErrCodeMessageAckFailed      ErrorCode = 1204
	ErrCodeMessageContentInvalid ErrorCode = 1205
	ErrCodeMessageSizeExceeded   ErrorCode = 1206

	ErrCodeQueueDriverNotFound ErrorCode = 1301
	ErrCodeQueueConnectionFail ErrorCode = 1302
	ErrCodeQueueOperationFail  ErrorCode = 1303
	ErrCodeQueueSubscribeFail  ErrorCode = 1304

	ErrCodeDelayTaskNotFound      ErrorCode = 1401
	ErrCodeDelayTaskCreateFail    ErrorCode = 1402
	ErrCodeDelayTaskCancelFail    ErrorCode = 1403
	ErrCodeDelayTaskInvalidStatus ErrorCode = 1404

	ErrCodeCleanupConfigNotFound ErrorCode = 1501
	ErrCodeCleanupOperationFail  ErrorCode = 1502

	ErrCodeMonitorServiceFail ErrorCode = 1601
	ErrCodeAlertServiceFail   ErrorCode = 1602

	ErrCodeRetryStrategyFail  ErrorCode = 1701
	ErrCodeRetryLimitExceeded ErrorCode = 1702

	ErrCodeValidationFailed ErrorCode = 1801
	ErrCodeCallbackFailed   ErrorCode = 1802
)

// BusinessError 业务错误
type BusinessError struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
	Details string    `json:"details,omitempty"`
	Lang    string    `json:"-"` // 语言代码，不序列化到JSON
}

// ErrorMessage 错误消息结构
type ErrorMessage struct {
	EN string `json:"en"`
	CN string `json:"cn"`
}

// 错误码消息映射表
var errorMessages = map[ErrorCode]ErrorMessage{
	// 通用错误码
	ErrCodeSuccess:         {EN: "Success", CN: "成功"},
	ErrCodeInternalError:   {EN: "Internal server error", CN: "内部服务器错误"},
	ErrCodeInvalidParam:    {EN: "Invalid parameter", CN: "参数错误"},
	ErrCodeUnauthorized:    {EN: "Unauthorized", CN: "未授权"},
	ErrCodeForbidden:       {EN: "Forbidden", CN: "禁止访问"},
	ErrCodeNotFound:        {EN: "Not found", CN: "资源不存在"},
	ErrCodeConflict:        {EN: "Conflict", CN: "资源冲突"},
	ErrCodeTooManyRequests: {EN: "Too many requests", CN: "请求过于频繁"},

	// Topic相关错误码
	ErrCodeTopicNotFound:      {EN: "Topic not found", CN: "Topic不存在"},
	ErrCodeTopicAlreadyExists: {EN: "Topic already exists", CN: "Topic已存在"},
	ErrCodeTopicInactive:      {EN: "Topic inactive", CN: "Topic未激活"},
	ErrCodeTopicNameInvalid:   {EN: "Topic name invalid", CN: "Topic名称无效"},
	ErrCodeTopicDriverInvalid: {EN: "Topic queue driver invalid", CN: "Topic队列驱动无效"},

	// Consumer相关错误码
	ErrCodeConsumerNotFound:        {EN: "Consumer not found", CN: "消费者不存在"},
	ErrCodeConsumerAlreadyExists:   {EN: "Consumer already exists", CN: "消费者已存在"},
	ErrCodeConsumerInactive:        {EN: "Consumer inactive", CN: "消费者未激活"},
	ErrCodeConsumerAlreadyRunning:  {EN: "Consumer already running", CN: "消费者已在运行"},
	ErrCodeConsumerCallbackInvalid: {EN: "Consumer callback URL invalid", CN: "消费者回调URL无效"},
	ErrCodeConsumerTimeoutInvalid:  {EN: "Consumer timeout invalid", CN: "消费者超时设置无效"},

	// Message相关错误码
	ErrCodeMessagePublishFailed:  {EN: "Message publish failed", CN: "消息发布失败"},
	ErrCodeMessageNotFound:       {EN: "Message not found", CN: "消息不存在"},
	ErrCodeMessageProcessFailed:  {EN: "Message process failed", CN: "消息处理失败"},
	ErrCodeMessageAckFailed:      {EN: "Message ACK failed", CN: "消息ACK失败"},
	ErrCodeMessageContentInvalid: {EN: "Message content invalid", CN: "消息内容无效"},
	ErrCodeMessageSizeExceeded:   {EN: "Message size exceeded", CN: "消息大小超限"},
}

func (e *BusinessError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("code: %d, message: %s, details: %s", e.Code, e.Message, e.Details)
	}
	return fmt.Sprintf("code: %d, message: %s", e.Code, e.Message)
}

// NewBusinessError 创建业务错误
func NewBusinessError(code ErrorCode, message string, details ...string) *BusinessError {
	err := &BusinessError{
		Code:    code,
		Message: message,
		Lang:    "cn", // 默认中文
	}
	if len(details) > 0 {
		err.Details = details[0]
	}
	return err
}

// NewBusinessErrorWithLang 创建带语言的业务错误
func NewBusinessErrorWithLang(code ErrorCode, lang string, details ...string) *BusinessError {
	message := GetErrorMessage(code, lang)
	err := &BusinessError{
		Code:    code,
		Message: message,
		Lang:    lang,
	}
	if len(details) > 0 {
		err.Details = details[0]
	}
	return err
}

// GetErrorMessage 获取错误消息
func GetErrorMessage(code ErrorCode, lang string) string {
	msg, exists := errorMessages[code]
	if !exists {
		return "Unknown error"
	}

	switch lang {
	case "en", "EN":
		return msg.EN
	case "cn", "CN", "zh", "ZH", "zh-CN", "zh-cn":
		return msg.CN
	default:
		return msg.CN // 默认中文
	}
}

// SetLanguage 设置错误语言
func (e *BusinessError) SetLanguage(lang string) *BusinessError {
	e.Lang = lang
	e.Message = GetErrorMessage(e.Code, lang)
	return e
}

// GetHTTPStatus 获取HTTP状态码
func (e *BusinessError) GetHTTPStatus() int {
	switch e.Code {
	case ErrCodeInvalidParam, ErrCodeValidationFailed:
		return http.StatusBadRequest
	case ErrCodeUnauthorized:
		return http.StatusUnauthorized
	case ErrCodeForbidden:
		return http.StatusForbidden
	case ErrCodeNotFound, ErrCodeTopicNotFound, ErrCodeConsumerNotFound, ErrCodeMessageNotFound,
		ErrCodeCleanupConfigNotFound, ErrCodeDelayTaskNotFound:
		return http.StatusNotFound
	case ErrCodeConflict, ErrCodeTopicAlreadyExists, ErrCodeConsumerAlreadyExists, ErrCodeConsumerAlreadyRunning:
		return http.StatusConflict
	case ErrCodeTooManyRequests, ErrCodeRetryLimitExceeded:
		return http.StatusTooManyRequests
	case ErrCodeTopicInactive, ErrCodeConsumerInactive, ErrCodeDelayTaskInvalidStatus:
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}

// 预定义错误
var (
	ErrInternalError = NewBusinessError(ErrCodeInternalError, "内部服务器错误")
	ErrInvalidParam  = NewBusinessError(ErrCodeInvalidParam, "参数错误")
	ErrUnauthorized  = NewBusinessError(ErrCodeUnauthorized, "未授权")
	ErrForbidden     = NewBusinessError(ErrCodeForbidden, "禁止访问")
	ErrNotFound      = NewBusinessError(ErrCodeNotFound, "资源不存在")

	// Topic相关错误
	ErrTopicNotFound      = NewBusinessError(ErrCodeTopicNotFound, "Topic不存在")
	ErrTopicAlreadyExists = NewBusinessError(ErrCodeTopicAlreadyExists, "Topic已存在")
	ErrTopicInactive      = NewBusinessError(ErrCodeTopicInactive, "Topic未激活")

	// Consumer相关错误
	ErrConsumerNotFound       = NewBusinessError(ErrCodeConsumerNotFound, "消费者不存在")
	ErrConsumerAlreadyExists  = NewBusinessError(ErrCodeConsumerAlreadyExists, "消费者已存在")
	ErrConsumerInactive       = NewBusinessError(ErrCodeConsumerInactive, "消费者未激活")
	ErrConsumerAlreadyRunning = NewBusinessError(ErrCodeConsumerAlreadyRunning, "消费者已在运行")

	// Message相关错误
	ErrMessagePublishFailed = NewBusinessError(ErrCodeMessagePublishFailed, "消息发布失败")
	ErrMessageNotFound      = NewBusinessError(ErrCodeMessageNotFound, "消息不存在")
	ErrMessageProcessFailed = NewBusinessError(ErrCodeMessageProcessFailed, "消息处理失败")
	ErrMessageAckFailed     = NewBusinessError(ErrCodeMessageAckFailed, "消息ACK失败")

	// Queue相关错误
	ErrQueueDriverNotFound = NewBusinessError(ErrCodeQueueDriverNotFound, "队列驱动不存在")
	ErrQueueConnectionFail = NewBusinessError(ErrCodeQueueConnectionFail, "队列连接失败")
	ErrQueueOperationFail  = NewBusinessError(ErrCodeQueueOperationFail, "队列操作失败")
	ErrQueueSubscribeFail  = NewBusinessError(ErrCodeQueueSubscribeFail, "队列订阅失败")

	// Cleanup相关错误
	ErrCleanupConfigNotFound = NewBusinessError(ErrCodeCleanupConfigNotFound, "清理配置不存在")
	ErrCleanupOperationFail  = NewBusinessError(ErrCodeCleanupOperationFail, "清理操作失败")

	// Monitor相关错误
	ErrMonitorServiceFail = NewBusinessError(ErrCodeMonitorServiceFail, "监控服务失败")
	ErrAlertServiceFail   = NewBusinessError(ErrCodeAlertServiceFail, "告警服务失败")

	// DelayTask相关错误
	ErrDelayTaskNotFound      = NewBusinessError(ErrCodeDelayTaskNotFound, "延时任务不存在")
	ErrDelayTaskCreateFail    = NewBusinessError(ErrCodeDelayTaskCreateFail, "延时任务创建失败")
	ErrDelayTaskCancelFail    = NewBusinessError(ErrCodeDelayTaskCancelFail, "延时任务取消失败")
	ErrDelayTaskInvalidStatus = NewBusinessError(ErrCodeDelayTaskInvalidStatus, "延时任务状态无效")

	// Retry相关错误
	ErrRetryStrategyFail  = NewBusinessError(ErrCodeRetryStrategyFail, "重试策略失败")
	ErrRetryLimitExceeded = NewBusinessError(ErrCodeRetryLimitExceeded, "重试次数超限")

	// 验证和回调相关错误
	ErrValidationFailed = NewBusinessError(ErrCodeValidationFailed, "参数验证失败")
	ErrCallbackFailed   = NewBusinessError(ErrCodeCallbackFailed, "回调失败")
)

// WrapError 包装错误
func WrapError(err error, code ErrorCode, message string) *BusinessError {
	if err == nil {
		return nil
	}
	return NewBusinessError(code, message, err.Error())
}

// IsBusinessError 判断是否为业务错误
func IsBusinessError(err error) (*BusinessError, bool) {
	if bizErr, ok := err.(*BusinessError); ok {
		return bizErr, true
	}
	return nil, false
}

// 快捷错误创建函数

// NotFoundError 创建资源不存在错误
func NotFoundError(resource string) *BusinessError {
	return NewBusinessError(ErrCodeNotFound, resource+"不存在")
}

// InvalidParamError 创建参数错误
func InvalidParamError(param string, reason string) *BusinessError {
	message := fmt.Sprintf("参数 %s 无效", param)
	if reason != "" {
		message += ": " + reason
	}
	return NewBusinessError(ErrCodeInvalidParam, message)
}

// ConflictError 创建资源冲突错误
func ConflictError(resource string, reason string) *BusinessError {
	message := resource + "已存在"
	if reason != "" {
		message += ": " + reason
	}
	return NewBusinessError(ErrCodeConflict, message)
}

// InternalError 创建内部错误
func InternalError(details string) *BusinessError {
	return NewBusinessError(ErrCodeInternalError, "内部服务器错误", details)
}

// ServiceUnavailableError 创建服务不可用错误
func ServiceUnavailableError(service string, reason string) *BusinessError {
	message := service + "服务不可用"
	if reason != "" {
		message += ": " + reason
	}
	return NewBusinessError(ErrCodeInternalError, message)
}

// TopicNotFoundError 创建Topic不存在错误
func TopicNotFoundError(topicName string) *BusinessError {
	return NewBusinessError(ErrCodeTopicNotFound, "Topic '"+topicName+"' 不存在")
}

// ConsumerNotFoundError 创建消费者不存在错误
func ConsumerNotFoundError(consumerID string) *BusinessError {
	return NewBusinessError(ErrCodeConsumerNotFound, "消费者 '"+consumerID+"' 不存在")
}

// MessageNotFoundError 创建消息不存在错误
func MessageNotFoundError(messageID string) *BusinessError {
	return NewBusinessError(ErrCodeMessageNotFound, "消息 '"+messageID+"' 不存在")
}

// DelayTaskNotFoundError 创建延时任务不存在错误
func DelayTaskNotFoundError(taskID string) *BusinessError {
	return NewBusinessError(ErrCodeDelayTaskNotFound, "延时任务 '"+taskID+"' 不存在")
}

// 错误码工具函数

// IsValidErrorCode 检查错误码是否有效
func IsValidErrorCode(code ErrorCode) bool {
	_, exists := errorMessages[code]
	return exists
}

// GetAllErrorCodes 获取所有错误码
func GetAllErrorCodes() []ErrorCode {
	codes := make([]ErrorCode, 0, len(errorMessages))
	for code := range errorMessages {
		codes = append(codes, code)
	}
	return codes
}

// GetErrorCodesByCategory 按类别获取错误码
func GetErrorCodesByCategory(category string) []ErrorCode {
	var codes []ErrorCode
	switch category {
	case "topic":
		codes = []ErrorCode{
			ErrCodeTopicNotFound, ErrCodeTopicAlreadyExists, ErrCodeTopicInactive,
			ErrCodeTopicNameInvalid, ErrCodeTopicDriverInvalid,
		}
	case "consumer":
		codes = []ErrorCode{
			ErrCodeConsumerNotFound, ErrCodeConsumerAlreadyExists, ErrCodeConsumerInactive,
			ErrCodeConsumerAlreadyRunning, ErrCodeConsumerCallbackInvalid, ErrCodeConsumerTimeoutInvalid,
		}
	case "message":
		codes = []ErrorCode{
			ErrCodeMessagePublishFailed, ErrCodeMessageNotFound, ErrCodeMessageProcessFailed,
			ErrCodeMessageAckFailed, ErrCodeMessageContentInvalid, ErrCodeMessageSizeExceeded,
		}
	default:
		codes = GetAllErrorCodes()
	}
	return codes
}

// ErrorCodeToHTTPStatus 错误码转换为HTTP状态码
func ErrorCodeToHTTPStatus(code ErrorCode) int {
	err := &BusinessError{Code: code}
	return err.GetHTTPStatus()
}

// CreateErrorFromHTTPStatus 从 HTTP状态码创建错误
func CreateErrorFromHTTPStatus(status int, message string) *BusinessError {
	var code ErrorCode
	switch status {
	case 400:
		code = ErrCodeInvalidParam
	case 401:
		code = ErrCodeUnauthorized
	case 403:
		code = ErrCodeForbidden
	case 404:
		code = ErrCodeNotFound
	case 409:
		code = ErrCodeConflict
	case 429:
		code = ErrCodeTooManyRequests
	default:
		code = ErrCodeInternalError
	}
	return NewBusinessError(code, message)
}
