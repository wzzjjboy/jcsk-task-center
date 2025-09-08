package errors

import (
	"fmt"
	"net/http"
)

// 业务错误码定义
const (
	// 通用错误码 1000-1999
	CodeSuccess           = 0
	CodeInternalError     = 1000
	CodeInvalidParams     = 1001
	CodeUnauthorized      = 1002
	CodeForbidden         = 1003
	CodeNotFound          = 1004
	CodeConflict          = 1005
	CodeTooManyRequests   = 1006

	// 邮件相关错误码 2000-2999
	CodeEmailInvalidFormat     = 2000
	CodeEmailSendFailed        = 2001
	CodeEmailTaskNotFound      = 2002
	CodeEmailAccountNotFound   = 2003
	CodeEmailAccountDisabled   = 2004
	CodeEmailTemplateNotFound  = 2005
	CodeEmailAttachmentTooLarge = 2006
	CodeEmailDomainBlacklisted = 2007

	// 账号管理错误码 3000-3999
	CodeAccountCreateFailed    = 3000
	CodeAccountUpdateFailed    = 3001
	CodeAccountDeleteFailed    = 3002
	CodeAccountTestFailed      = 3003
	CodeAccountNotAvailable    = 3004
	CodeAccountSuspended       = 3005

	// 规则引擎错误码 4000-4999
	CodeRuleCreateFailed       = 4000
	CodeRuleUpdateFailed       = 4001
	CodeRuleDeleteFailed       = 4002
	CodeRuleExecuteFailed      = 4003
	CodeRuleNotFound           = 4004
	CodeRuleConditionInvalid   = 4005

	// 数据清理错误码 5000-5999
	CodeCleanupConfigInvalid   = 5000
	CodeCleanupExecuteFailed   = 5001
	CodeExportDataFailed       = 5002
	CodeExportNotFound         = 5003

	// 监控告警错误码 6000-6999
	CodeAlertRuleCreateFailed  = 6000
	CodeAlertRuleUpdateFailed  = 6001
	CodeAlertRuleDeleteFailed  = 6002
	CodeAlertRuleNotFound      = 6003
	CodeMetricsQueryFailed     = 6004
)

// BusinessError 业务错误
type BusinessError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

func (e *BusinessError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("code: %d, message: %s, details: %s", e.Code, e.Message, e.Details)
	}
	return fmt.Sprintf("code: %d, message: %s", e.Code, e.Message)
}

// NewBusinessError 创建业务错误
func NewBusinessError(code int, message string, details ...string) *BusinessError {
	err := &BusinessError{
		Code:    code,
		Message: message,
	}
	if len(details) > 0 {
		err.Details = details[0]
	}
	return err
}

// 预定义错误
var (
	ErrInternalError     = NewBusinessError(CodeInternalError, "内部服务器错误")
	ErrInvalidParams     = NewBusinessError(CodeInvalidParams, "请求参数无效")
	ErrUnauthorized      = NewBusinessError(CodeUnauthorized, "未授权访问")
	ErrForbidden         = NewBusinessError(CodeForbidden, "禁止访问")
	ErrNotFound          = NewBusinessError(CodeNotFound, "资源不存在")
	ErrConflict          = NewBusinessError(CodeConflict, "资源冲突")
	ErrTooManyRequests   = NewBusinessError(CodeTooManyRequests, "请求过于频繁")

	// 邮件相关错误
	ErrEmailInvalidFormat     = NewBusinessError(CodeEmailInvalidFormat, "邮箱格式无效")
	ErrEmailSendFailed        = NewBusinessError(CodeEmailSendFailed, "邮件发送失败")
	ErrEmailTaskNotFound      = NewBusinessError(CodeEmailTaskNotFound, "邮件任务不存在")
	ErrEmailAccountNotFound   = NewBusinessError(CodeEmailAccountNotFound, "邮件账号不存在")
	ErrEmailAccountDisabled   = NewBusinessError(CodeEmailAccountDisabled, "邮件账号已禁用")
	ErrEmailTemplateNotFound  = NewBusinessError(CodeEmailTemplateNotFound, "邮件模板不存在")
	ErrEmailAttachmentTooLarge = NewBusinessError(CodeEmailAttachmentTooLarge, "附件过大")
	ErrEmailDomainBlacklisted = NewBusinessError(CodeEmailDomainBlacklisted, "收件人域名在黑名单中")

	// 账号管理错误
	ErrAccountCreateFailed    = NewBusinessError(CodeAccountCreateFailed, "账号创建失败")
	ErrAccountUpdateFailed    = NewBusinessError(CodeAccountUpdateFailed, "账号更新失败")
	ErrAccountDeleteFailed    = NewBusinessError(CodeAccountDeleteFailed, "账号删除失败")
	ErrAccountTestFailed      = NewBusinessError(CodeAccountTestFailed, "账号连接测试失败")
	ErrAccountNotAvailable    = NewBusinessError(CodeAccountNotAvailable, "没有可用的邮件账号")
	ErrAccountSuspended       = NewBusinessError(CodeAccountSuspended, "账号已被暂停")

	// 规则引擎错误
	ErrRuleCreateFailed       = NewBusinessError(CodeRuleCreateFailed, "规则创建失败")
	ErrRuleUpdateFailed       = NewBusinessError(CodeRuleUpdateFailed, "规则更新失败")
	ErrRuleDeleteFailed       = NewBusinessError(CodeRuleDeleteFailed, "规则删除失败")
	ErrRuleExecuteFailed      = NewBusinessError(CodeRuleExecuteFailed, "规则执行失败")
	ErrRuleNotFound           = NewBusinessError(CodeRuleNotFound, "规则不存在")
	ErrRuleConditionInvalid   = NewBusinessError(CodeRuleConditionInvalid, "规则条件无效")

	// 数据清理错误
	ErrCleanupConfigInvalid   = NewBusinessError(CodeCleanupConfigInvalid, "清理配置无效")
	ErrCleanupExecuteFailed   = NewBusinessError(CodeCleanupExecuteFailed, "数据清理执行失败")
	ErrExportDataFailed       = NewBusinessError(CodeExportDataFailed, "数据导出失败")
	ErrExportNotFound         = NewBusinessError(CodeExportNotFound, "导出任务不存在")

	// 监控告警错误
	ErrAlertRuleCreateFailed  = NewBusinessError(CodeAlertRuleCreateFailed, "告警规则创建失败")
	ErrAlertRuleUpdateFailed  = NewBusinessError(CodeAlertRuleUpdateFailed, "告警规则更新失败")
	ErrAlertRuleDeleteFailed  = NewBusinessError(CodeAlertRuleDeleteFailed, "告警规则删除失败")
	ErrAlertRuleNotFound      = NewBusinessError(CodeAlertRuleNotFound, "告警规则不存在")
	ErrMetricsQueryFailed     = NewBusinessError(CodeMetricsQueryFailed, "监控指标查询失败")
)

// GetHTTPStatusCode 根据业务错误码获取HTTP状态码
func GetHTTPStatusCode(code int) int {
	switch {
	case code == CodeSuccess:
		return http.StatusOK
	case code == CodeInvalidParams:
		return http.StatusBadRequest
	case code == CodeUnauthorized:
		return http.StatusUnauthorized
	case code == CodeForbidden:
		return http.StatusForbidden
	case code == CodeNotFound:
		return http.StatusNotFound
	case code == CodeConflict:
		return http.StatusConflict
	case code == CodeTooManyRequests:
		return http.StatusTooManyRequests
	case code >= 2000 && code < 7000:
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
