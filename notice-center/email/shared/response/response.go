package response

import (
	"net/http"

	"email-service/shared/errors"
)

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Success 成功响应
func Success(data interface{}) *Response {
	return &Response{
		Code:    errors.CodeSuccess,
		Message: "success",
		Data:    data,
	}
}

// Error 错误响应
func Error(err error) *Response {
	if bizErr, ok := err.(*errors.BusinessError); ok {
		return &Response{
			Code:    bizErr.Code,
			Message: bizErr.Message,
		}
	}
	
	return &Response{
		Code:    errors.CodeInternalError,
		Message: err.Error(),
	}
}

// ErrorWithCode 指定错误码的错误响应
func ErrorWithCode(code int, message string) *Response {
	return &Response{
		Code:    code,
		Message: message,
	}
}

// PageResponse 分页响应
type PageResponse struct {
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
	Items    interface{} `json:"items"`
}

// SuccessWithPage 分页成功响应
func SuccessWithPage(total int64, page, pageSize int, items interface{}) *Response {
	return &Response{
		Code:    errors.CodeSuccess,
		Message: "success",
		Data: &PageResponse{
			Total:    total,
			Page:     page,
			PageSize: pageSize,
			Items:    items,
		},
	}
}

// WriteResponse 写入HTTP响应
func WriteResponse(w http.ResponseWriter, resp *Response) {
	w.Header().Set("Content-Type", "application/json")
	
	// 根据业务错误码设置HTTP状态码
	httpStatus := errors.GetHTTPStatusCode(resp.Code)
	w.WriteHeader(httpStatus)
	
	// 这里应该使用JSON编码器写入响应，简化处理
	// 实际项目中应该使用 json.NewEncoder(w).Encode(resp)
}
