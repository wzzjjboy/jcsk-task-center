package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// PublishMessageRequest 发布消息请求
type PublishMessageRequest struct {
	TopicName string            `json:"topic_name"`
	Content   string            `json:"content"`
	Headers   map[string]string `json:"headers,omitempty"`
	TraceId   string            `json:"trace_id,omitempty"`
}

// PublishMessageResponse 发布消息响应
type PublishMessageResponse struct {
	MessageId string `json:"message_id"`
	Status    string `json:"status"`
	Message   string `json:"message"`
}

// HealthResponse 健康检查响应
type HealthResponse struct {
	Status    string            `json:"status"`
	Timestamp string            `json:"timestamp"`
	Services  map[string]string `json:"services"`
}

// 模拟消息中心服务
func main() {
	r := mux.NewRouter()

	// 健康检查接口
	r.HandleFunc("/api/v1/health", healthCheckHandler).Methods("GET")

	// 发布消息接口
	r.HandleFunc("/api/v1/messages", publishMessageHandler).Methods("POST")

	// 启动服务
	fmt.Println("🚀 启动模拟消息中心服务...")
	fmt.Println("📡 健康检查: http://localhost:8091/api/v1/health")
	fmt.Println("📤 发布消息: http://localhost:8091/api/v1/messages")
	fmt.Println("⏹️  按 Ctrl+C 停止服务")

	log.Fatal(http.ListenAndServe(":8091", r))
}

// 健康检查处理器
func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	response := HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now().Format(time.RFC3339),
		Services: map[string]string{
			"database": "healthy",
			"queue":    "healthy",
			"cache":    "healthy",
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)

	log.Printf("✅ 健康检查请求 - 状态: %s", response.Status)
}

// 发布消息处理器
func publishMessageHandler(w http.ResponseWriter, r *http.Request) {
	var req PublishMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// 生成消息ID
	messageId := fmt.Sprintf("msg_%d", time.Now().UnixNano())

	// 模拟处理消息
	log.Printf("📨 收到消息发布请求:")
	log.Printf("  - Topic: %s", req.TopicName)
	log.Printf("  - TraceId: %s", req.TraceId)
	log.Printf("  - Headers: %v", req.Headers)
	log.Printf("  - Content Length: %d bytes", len(req.Content))

	// 如果是邮件任务，解析并显示邮件信息
	if req.TopicName == "email_tasks" {
		var emailData map[string]interface{}
		if err := json.Unmarshal([]byte(req.Content), &emailData); err == nil {
			if subject, ok := emailData["subject"].(string); ok {
				log.Printf("  - 邮件主题: %s", subject)
			}
			if to, ok := emailData["to"].([]interface{}); ok && len(to) > 0 {
				log.Printf("  - 收件人: %v", to)
			}
		}
	}

	response := PublishMessageResponse{
		MessageId: messageId,
		Status:    "accepted",
		Message:   "Message published successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)

	log.Printf("✅ 消息发布成功 - MessageId: %s", messageId)
}
