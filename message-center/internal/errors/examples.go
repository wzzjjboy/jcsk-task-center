package errors

import (
	"fmt"
	"testing"
	"net/http"
)

// 错误码使用示例

// ExampleBasicUsage 基本错误使用示例
func ExampleBasicUsage() {
	// 创建业务错误
	err := NewBusinessError(ErrCodeTopicNotFound, "指定的Topic不存在")
	fmt.Printf("错误码: %d, 消息: %s\n", err.Code, err.Message)

	// 带详情的错误
	err = NewBusinessError(ErrCodeMessageProcessFailed, "消息处理失败", "处理器超时")
	fmt.Printf("错误: %s\n", err.Error())
}

// ExampleInternationalization 国际化使用示例
func ExampleInternationalization() {
	// 创建英文错误
	err := NewBusinessErrorWithLang(ErrCodeTopicNotFound, "en")
	fmt.Printf("English: %s\n", err.Message)

	// 创建中文错误
	err = NewBusinessErrorWithLang(ErrCodeTopicNotFound, "cn")
	fmt.Printf("中文: %s\n", err.Message)

	// 动态切换语言
	err.SetLanguage("en")
	fmt.Printf("Switched to English: %s\n", err.Message)
}

// ExampleHTTPMapping HTTP状态码映射示例
func ExampleHTTPMapping() {
	testCases := []ErrorCode{
		ErrCodeInvalidParam,
		ErrCodeTopicNotFound,
		ErrCodeConsumerAlreadyRunning,
		ErrCodeRetryLimitExceeded,
		ErrCodeInternalError,
	}

	for _, code := range testCases {
		err := NewBusinessError(code, GetErrorMessage(code, "en"))
		httpStatus := err.GetHTTPStatus()
		fmt.Printf("错误码: %d -> HTTP状态码: %d\n", code, httpStatus)
	}
}

// ExampleQuickErrorCreation 快捷错误创建示例
func ExampleQuickErrorCreation() {
	// 使用预定义的快捷函数
	topicErr := TopicNotFoundError("test-topic")
	fmt.Printf("Topic错误: %s\n", topicErr.Message)

	consumerErr := ConsumerNotFoundError("consumer-123")
	fmt.Printf("Consumer错误: %s\n", consumerErr.Message)

	paramErr := InvalidParamError("timeout", "值必须在5-300秒之间")
	fmt.Printf("参数错误: %s\n", paramErr.Message)
}

// ExampleErrorHandling 错误处理示例
func ExampleErrorHandling() {
	// 模拟一个可能返回业务错误的函数
	simulateOperation := func() error {
		return NewBusinessError(ErrCodeTopicInactive, "Topic处于非活跃状态")
	}

	err := simulateOperation()
	if err != nil {
		if bizErr, ok := IsBusinessError(err); ok {
			switch bizErr.Code {
			case ErrCodeTopicNotFound:
				fmt.Println("处理Topic不存在的情况")
			case ErrCodeTopicInactive:
				fmt.Println("处理Topic未激活的情况")
			default:
				fmt.Printf("处理其他业务错误: %s\n", bizErr.Message)
			}
		} else {
			fmt.Printf("处理系统错误: %s\n", err.Error())
		}
	}
}

// ExampleErrorValidation 错误码验证示例
func ExampleErrorValidation() {
	// 检查错误码是否有效
	validCode := ErrCodeTopicNotFound
	invalidCode := ErrorCode(9999)

	fmt.Printf("错误码 %d 是否有效: %t\n", validCode, IsValidErrorCode(validCode))
	fmt.Printf("错误码 %d 是否有效: %t\n", invalidCode, IsValidErrorCode(invalidCode))

	// 获取特定类别的错误码
	topicCodes := GetErrorCodesByCategory("topic")
	fmt.Printf("Topic相关错误码: %v\n", topicCodes)
}

// ExampleMiddlewareUsage 中间件使用示例
func ExampleMiddlewareUsage() {
	// 模拟中间件中的错误处理
	handleError := func(err error, lang string) (int, interface{}) {
		if bizErr, ok := IsBusinessError(err); ok {
			// 设置语言
			bizErr.SetLanguage(lang)
			
			return bizErr.GetHTTPStatus(), map[string]interface{}{
				"code":    bizErr.Code,
				"message": bizErr.Message,
				"details": bizErr.Details,
			}
		}
		
		// 处理非业务错误
		return http.StatusInternalServerError, map[string]interface{}{
			"code":    ErrCodeInternalError,
			"message": GetErrorMessage(ErrCodeInternalError, lang),
		}
	}

	// 测试不同语言的错误处理
	err := NewBusinessError(ErrCodeTopicNotFound, "")
	
	status, resp := handleError(err, "en")
	fmt.Printf("English response: status=%d, body=%+v\n", status, resp)
	
	status, resp = handleError(err, "cn")
	fmt.Printf("中文响应: status=%d, body=%+v\n", status, resp)
}

// 测试函数示例

func TestErrorCodeSystem(t *testing.T) {
	t.Run("BasicErrorCreation", func(t *testing.T) {
		err := NewBusinessError(ErrCodeTopicNotFound, "Topic不存在")
		
		if err.Code != ErrCodeTopicNotFound {
			t.Errorf("Expected code %d, got %d", ErrCodeTopicNotFound, err.Code)
		}
		
		if err.Message == "" {
			t.Error("Expected non-empty message")
		}
	})

	t.Run("Internationalization", func(t *testing.T) {
		enErr := NewBusinessErrorWithLang(ErrCodeTopicNotFound, "en")
		cnErr := NewBusinessErrorWithLang(ErrCodeTopicNotFound, "cn")
		
		if enErr.Message == cnErr.Message {
			t.Error("English and Chinese messages should be different")
		}
		
		if enErr.Message != "Topic not found" {
			t.Errorf("Expected 'Topic not found', got '%s'", enErr.Message)
		}
		
		if cnErr.Message != "Topic不存在" {
			t.Errorf("Expected 'Topic不存在', got '%s'", cnErr.Message)
		}
	})

	t.Run("HTTPStatusMapping", func(t *testing.T) {
		testCases := map[ErrorCode]int{
			ErrCodeInvalidParam:           http.StatusBadRequest,
			ErrCodeTopicNotFound:          http.StatusNotFound,
			ErrCodeConsumerAlreadyRunning: http.StatusConflict,
			ErrCodeRetryLimitExceeded:     http.StatusTooManyRequests,
			ErrCodeInternalError:          http.StatusInternalServerError,
		}
		
		for code, expectedStatus := range testCases {
			err := NewBusinessError(code, "")
			actualStatus := err.GetHTTPStatus()
			
			if actualStatus != expectedStatus {
				t.Errorf("Code %d: expected status %d, got %d", code, expectedStatus, actualStatus)
			}
		}
	})

	t.Run("ErrorValidation", func(t *testing.T) {
		validCode := ErrCodeTopicNotFound
		invalidCode := ErrorCode(9999)
		
		if !IsValidErrorCode(validCode) {
			t.Errorf("Code %d should be valid", validCode)
		}
		
		if IsValidErrorCode(invalidCode) {
			t.Errorf("Code %d should be invalid", invalidCode)
		}
	})
}

// BenchmarkErrorCreation 错误创建性能基准测试
func BenchmarkErrorCreation(b *testing.B) {
	b.Run("BasicError", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			NewBusinessError(ErrCodeTopicNotFound, "Topic不存在")
		}
	})

	b.Run("ErrorWithLang", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			NewBusinessErrorWithLang(ErrCodeTopicNotFound, "en")
		}
	})

	b.Run("ErrorMessageLookup", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			GetErrorMessage(ErrCodeTopicNotFound, "en")
		}
	})
}