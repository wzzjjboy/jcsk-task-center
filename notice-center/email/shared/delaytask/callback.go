package delaytask

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"email-service/shared/errors"
	"email-service/shared/response"
)

// CallbackHandler 回调处理器
type CallbackHandler struct {
	secretKey string
	processor CallbackProcessor
}

// CallbackProcessor 回调处理器接口
type CallbackProcessor interface {
	ProcessCallback(ctx context.Context, data *EmailTaskData) error
}

// CallbackRequest 回调请求
type CallbackRequest struct {
	TaskID    string                 `json:"task_id"`
	Data      map[string]interface{} `json:"data"`
	Timestamp int64                  `json:"timestamp"`
	Signature string                 `json:"signature"`
}

// CallbackResponse 回调响应
type CallbackResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	TaskID  string `json:"task_id"`
}

// NewCallbackHandler 创建回调处理器
func NewCallbackHandler(secretKey string, processor CallbackProcessor) *CallbackHandler {
	return &CallbackHandler{
		secretKey: secretKey,
		processor: processor,
	}
}

// HandleCallback 处理回调请求
func (h *CallbackHandler) HandleCallback(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	
	// 解析请求
	var req CallbackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeErrorResponse(w, errors.ErrInvalidParams.Code, "invalid request body")
		return
	}
	
	// 验证必填字段
	if req.TaskID == "" {
		h.writeErrorResponse(w, errors.ErrInvalidParams.Code, "task_id is required")
		return
	}
	
	// 验证签名
	if h.secretKey != "" {
		if !h.verifySignature(&req) {
			h.writeErrorResponse(w, errors.ErrUnauthorized.Code, "invalid signature")
			return
		}
	}
	
	// 验证时间戳（防止重放攻击）
	if req.Timestamp > 0 {
		now := time.Now().Unix()
		if abs(now-req.Timestamp) > 300 { // 5分钟内有效
			h.writeErrorResponse(w, errors.ErrUnauthorized.Code, "timestamp expired")
			return
		}
	}
	
	// 解析邮件任务数据
	emailData, err := ParseEmailTaskData(req.Data)
	if err != nil {
		h.writeErrorResponse(w, errors.ErrInvalidParams.Code, "invalid email task data")
		return
	}
	
	// 处理回调
	if err := h.processor.ProcessCallback(ctx, emailData); err != nil {
		h.writeErrorResponse(w, errors.ErrInternalError.Code, err.Error())
		return
	}
	
	// 返回成功响应
	resp := &CallbackResponse{
		Success: true,
		Message: "callback processed successfully",
		TaskID:  req.TaskID,
	}
	
	h.writeSuccessResponse(w, resp)
}

// verifySignature 验证签名
func (h *CallbackHandler) verifySignature(req *CallbackRequest) bool {
	if h.secretKey == "" {
		return true // 如果没有设置密钥，跳过验证
	}
	
	// 构造签名字符串
	signStr := fmt.Sprintf("%s:%d", req.TaskID, req.Timestamp)
	if dataBytes, err := json.Marshal(req.Data); err == nil {
		signStr += ":" + string(dataBytes)
	}
	
	// 计算HMAC-SHA256签名
	mac := hmac.New(sha256.New, []byte(h.secretKey))
	mac.Write([]byte(signStr))
	expectedSignature := hex.EncodeToString(mac.Sum(nil))
	
	return hmac.Equal([]byte(req.Signature), []byte(expectedSignature))
}

// writeSuccessResponse 写入成功响应
func (h *CallbackHandler) writeSuccessResponse(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	
	resp := response.Success(data)
	json.NewEncoder(w).Encode(resp)
}

// writeErrorResponse 写入错误响应
func (h *CallbackHandler) writeErrorResponse(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	
	httpStatus := errors.GetHTTPStatusCode(code)
	w.WriteHeader(httpStatus)
	
	resp := response.ErrorWithCode(code, message)
	json.NewEncoder(w).Encode(resp)
}

// abs 计算绝对值
func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

// GenerateSignature 生成签名（用于客户端）
func GenerateSignature(secretKey, taskID string, timestamp int64, data map[string]interface{}) (string, error) {
	// 构造签名字符串
	signStr := fmt.Sprintf("%s:%d", taskID, timestamp)
	if dataBytes, err := json.Marshal(data); err == nil {
		signStr += ":" + string(dataBytes)
	} else {
		return "", err
	}
	
	// 计算HMAC-SHA256签名
	mac := hmac.New(sha256.New, []byte(secretKey))
	mac.Write([]byte(signStr))
	signature := hex.EncodeToString(mac.Sum(nil))
	
	return signature, nil
}

// ValidateCallbackRequest 验证回调请求
func ValidateCallbackRequest(req *CallbackRequest) error {
	if req.TaskID == "" {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "task_id is required")
	}
	
	if req.Data == nil {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "data is required")
	}
	
	// 验证邮件任务数据
	emailData, err := ParseEmailTaskData(req.Data)
	if err != nil {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "invalid email task data")
	}
	
	if emailData.TaskID == "" {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "email task_id is required")
	}
	
	if len(emailData.To) == 0 {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "email to addresses are required")
	}
	
	if emailData.Subject == "" {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "email subject is required")
	}
	
	if emailData.Content == "" {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "email content is required")
	}
	
	return nil
}
