package middleware

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// ValidationError 验证错误
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Value   string `json:"value,omitempty"`
}

// ValidationErrors 验证错误集合
type ValidationErrors []ValidationError

func (ve ValidationErrors) Error() string {
	if len(ve) == 0 {
		return ""
	}
	var messages []string
	for _, err := range ve {
		messages = append(messages, fmt.Sprintf("%s: %s", err.Field, err.Message))
	}
	return strings.Join(messages, "; ")
}

// ErrorResponse 统一错误响应格式
type ErrorResponse struct {
	Code      int                    `json:"code"`
	Message   string                 `json:"message"`
	Details   interface{}            `json:"details,omitempty"`
	Timestamp string                 `json:"timestamp"`
	Path      string                 `json:"path"`
	RequestID string                 `json:"request_id,omitempty"`
	Errors    []ValidationError      `json:"errors,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
}

// Validator 参数验证器
type Validator struct {
	rules map[string][]ValidationRule
}

// ValidationRule 验证规则
type ValidationRule struct {
	Type    string
	Params  []string
	Message string
}

// NewValidator 创建新的验证器
func NewValidator() *Validator {
	return &Validator{
		rules: make(map[string][]ValidationRule),
	}
}

// AddRule 添加验证规则
func (v *Validator) AddRule(field string, rule ValidationRule) {
	v.rules[field] = append(v.rules[field], rule)
}

// Validate 验证结构体
func (v *Validator) Validate(data interface{}) ValidationErrors {
	var errors ValidationErrors

	val := reflect.ValueOf(data)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	typ := val.Type()

	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		fieldValue := val.Field(i)

		// 获取字段的JSON标签名
		jsonTag := field.Tag.Get("json")
		fieldName := field.Name
		if jsonTag != "" && jsonTag != "-" {
			parts := strings.Split(jsonTag, ",")
			if parts[0] != "" {
				fieldName = parts[0]
			}
		}

		// 获取验证标签
		validateTag := field.Tag.Get("validate")
		if validateTag == "" {
			continue
		}

		// 解析验证规则
		rules := parseValidationRules(validateTag)

		// 执行验证
		for _, rule := range rules {
			if err := v.validateField(fieldName, fieldValue, rule); err != nil {
				errors = append(errors, *err)
			}
		}
	}

	return errors
}

// parseValidationRules 解析验证规则
func parseValidationRules(tag string) []ValidationRule {
	var rules []ValidationRule

	parts := strings.Split(tag, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		// 解析规则和参数
		ruleParts := strings.Split(part, "=")
		ruleType := ruleParts[0]
		var params []string

		if len(ruleParts) > 1 {
			params = strings.Split(ruleParts[1], "|")
		}

		rules = append(rules, ValidationRule{
			Type:   ruleType,
			Params: params,
		})
	}

	return rules
}

// validateField 验证单个字段
func (v *Validator) validateField(fieldName string, fieldValue reflect.Value, rule ValidationRule) *ValidationError {
	switch rule.Type {
	case "required":
		return v.validateRequired(fieldName, fieldValue)
	case "url":
		return v.validateURL(fieldName, fieldValue)
	case "min":
		return v.validateMin(fieldName, fieldValue, rule.Params)
	case "max":
		return v.validateMax(fieldName, fieldValue, rule.Params)
	case "oneof":
		return v.validateOneOf(fieldName, fieldValue, rule.Params)
	case "duration":
		return v.validateDuration(fieldName, fieldValue)
	case "json":
		return v.validateJSON(fieldName, fieldValue)
	default:
		return nil
	}
}

// validateRequired 验证必填字段
func (v *Validator) validateRequired(fieldName string, fieldValue reflect.Value) *ValidationError {
	if !fieldValue.IsValid() {
		return &ValidationError{
			Field:   fieldName,
			Message: "field is required",
		}
	}

	switch fieldValue.Kind() {
	case reflect.String:
		if fieldValue.String() == "" {
			return &ValidationError{
				Field:   fieldName,
				Message: "field is required",
			}
		}
	case reflect.Slice, reflect.Map, reflect.Array:
		if fieldValue.Len() == 0 {
			return &ValidationError{
				Field:   fieldName,
				Message: "field is required",
			}
		}
	case reflect.Ptr, reflect.Interface:
		if fieldValue.IsNil() {
			return &ValidationError{
				Field:   fieldName,
				Message: "field is required",
			}
		}
	}

	return nil
}

// validateURL 验证URL格式
func (v *Validator) validateURL(fieldName string, fieldValue reflect.Value) *ValidationError {
	if fieldValue.Kind() != reflect.String {
		return nil
	}

	urlStr := fieldValue.String()
	if urlStr == "" {
		return nil
	}

	if _, err := url.Parse(urlStr); err != nil {
		return &ValidationError{
			Field:   fieldName,
			Message: "invalid URL format",
			Value:   urlStr,
		}
	}

	// 检查URL scheme
	if !strings.HasPrefix(urlStr, "http://") && !strings.HasPrefix(urlStr, "https://") {
		return &ValidationError{
			Field:   fieldName,
			Message: "URL must start with http:// or https://",
			Value:   urlStr,
		}
	}

	return nil
}

// validateMin 验证最小值
func (v *Validator) validateMin(fieldName string, fieldValue reflect.Value, params []string) *ValidationError {
	if len(params) == 0 {
		return nil
	}

	minVal, err := strconv.ParseFloat(params[0], 64)
	if err != nil {
		return nil
	}

	var actualVal float64
	switch fieldValue.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		actualVal = float64(fieldValue.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		actualVal = float64(fieldValue.Uint())
	case reflect.Float32, reflect.Float64:
		actualVal = fieldValue.Float()
	case reflect.String:
		if float64(len(fieldValue.String())) < minVal {
			return &ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("minimum length is %v", minVal),
				Value:   fieldValue.String(),
			}
		}
		return nil
	default:
		return nil
	}

	if actualVal < minVal {
		return &ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("minimum value is %v", minVal),
			Value:   fmt.Sprintf("%v", actualVal),
		}
	}

	return nil
}

// validateMax 验证最大值
func (v *Validator) validateMax(fieldName string, fieldValue reflect.Value, params []string) *ValidationError {
	if len(params) == 0 {
		return nil
	}

	maxVal, err := strconv.ParseFloat(params[0], 64)
	if err != nil {
		return nil
	}

	var actualVal float64
	switch fieldValue.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		actualVal = float64(fieldValue.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		actualVal = float64(fieldValue.Uint())
	case reflect.Float32, reflect.Float64:
		actualVal = fieldValue.Float()
	case reflect.String:
		if float64(len(fieldValue.String())) > maxVal {
			return &ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("maximum length is %v", maxVal),
				Value:   fieldValue.String(),
			}
		}
		return nil
	default:
		return nil
	}

	if actualVal > maxVal {
		return &ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("maximum value is %v", maxVal),
			Value:   fmt.Sprintf("%v", actualVal),
		}
	}

	return nil
}

// validateOneOf 验证枚举值
func (v *Validator) validateOneOf(fieldName string, fieldValue reflect.Value, params []string) *ValidationError {
	if fieldValue.Kind() != reflect.String {
		return nil
	}

	value := fieldValue.String()
	if value == "" {
		return nil
	}

	for _, param := range params {
		if value == param {
			return nil
		}
	}

	return &ValidationError{
		Field:   fieldName,
		Message: fmt.Sprintf("must be one of: %s", strings.Join(params, ", ")),
		Value:   value,
	}
}

// validateDuration 验证时间间隔格式
func (v *Validator) validateDuration(fieldName string, fieldValue reflect.Value) *ValidationError {
	if fieldValue.Kind() != reflect.String {
		return nil
	}

	value := fieldValue.String()
	if value == "" {
		return nil
	}

	if _, err := time.ParseDuration(value); err != nil {
		return &ValidationError{
			Field:   fieldName,
			Message: "invalid duration format (e.g., 1s, 2m, 3h)",
			Value:   value,
		}
	}

	return nil
}

// validateJSON 验证JSON格式
func (v *Validator) validateJSON(fieldName string, fieldValue reflect.Value) *ValidationError {
	if fieldValue.Kind() != reflect.String {
		return nil
	}

	value := fieldValue.String()
	if value == "" {
		return nil
	}

	var js json.RawMessage
	if err := json.Unmarshal([]byte(value), &js); err != nil {
		return &ValidationError{
			Field:   fieldName,
			Message: "invalid JSON format",
			Value:   value,
		}
	}

	return nil
}

// ValidationMiddleware 参数验证中间件
func ValidationMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 设置请求ID
			requestID := r.Header.Get("X-Request-ID")
			if requestID == "" {
				requestID = generateRequestID()
			}

			// 将请求ID添加到context中
			r = r.WithContext(logx.ContextWithFields(r.Context(), logx.Field("request_id", requestID)))

			next.ServeHTTP(w, r)
		})
	}
}

// ErrorHandlerMiddleware 统一错误处理中间件
func ErrorHandlerMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					logx.Errorf("Panic recovered: %v", err)

					errorResp := ErrorResponse{
						Code:      http.StatusInternalServerError,
						Message:   "Internal server error",
						Timestamp: time.Now().Format(time.RFC3339),
						Path:      r.URL.Path,
						RequestID: getRequestID(r),
					}

					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusInternalServerError)
					json.NewEncoder(w).Encode(errorResp)
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}

// WriteErrorResponse 写入错误响应
func WriteErrorResponse(w http.ResponseWriter, r *http.Request, code int, message string, details interface{}) {
	errorResp := ErrorResponse{
		Code:      code,
		Message:   message,
		Details:   details,
		Timestamp: time.Now().Format(time.RFC3339),
		Path:      r.URL.Path,
		RequestID: getRequestID(r),
	}

	// 如果是验证错误，添加错误详情
	if validationErrors, ok := details.(ValidationErrors); ok {
		errorResp.Errors = validationErrors
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(errorResp)
}

// WriteValidationErrorResponse 写入验证错误响应
func WriteValidationErrorResponse(w http.ResponseWriter, r *http.Request, errors ValidationErrors) {
	WriteErrorResponse(w, r, http.StatusBadRequest, "Validation failed", errors)
}

// generateRequestID 生成请求ID
func generateRequestID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// getRequestID 获取请求ID
func getRequestID(r *http.Request) string {
	if requestID := r.Header.Get("X-Request-ID"); requestID != "" {
		return requestID
	}
	return generateRequestID()
}

// ValidateStruct 验证结构体的便捷函数
func ValidateStruct(data interface{}) ValidationErrors {
	validator := NewValidator()
	return validator.Validate(data)
}
