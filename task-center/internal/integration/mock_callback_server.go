package integration

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"
)

// MockResponse 定义模拟响应
type MockResponse struct {
	StatusCode int           `json:"status_code"`
	Body       string        `json:"body"`
	Delay      time.Duration `json:"delay"`
	ShouldFail bool          `json:"should_fail"` // 模拟网络错误
}

// CallbackScenario 定义回调场景
type CallbackScenario struct {
	Name        string         `json:"name"`
	Responses   []MockResponse `json:"responses"`
	CurrentCall int            `json:"current_call"`
}

// CallbackRecord 记录回调历史
type CallbackRecord struct {
	Timestamp  time.Time         `json:"timestamp"`
	URL        string            `json:"url"`
	Method     string            `json:"method"`
	Headers    map[string]string `json:"headers"`
	Body       string            `json:"body"`
	Response   MockResponse      `json:"response"`
	CallNumber int               `json:"call_number"`
	TaskID     string            `json:"task_id"`
}

// MockCallbackServer 智能Mock回调服务器
type MockCallbackServer struct {
	server      *httptest.Server
	scenarios   map[string]*CallbackScenario
	callHistory []CallbackRecord
	mu          sync.RWMutex
}

// NewMockCallbackServer 创建新的Mock回调服务器
func NewMockCallbackServer() *MockCallbackServer {
	mcs := &MockCallbackServer{
		scenarios:   make(map[string]*CallbackScenario),
		callHistory: make([]CallbackRecord, 0),
	}

	// 创建HTTP服务器
	mux := http.NewServeMux()
	mux.HandleFunc("/callback/", mcs.handleCallback)
	mcs.server = httptest.NewServer(mux)

	return mcs
}

// Close 关闭Mock服务器
func (mcs *MockCallbackServer) Close() {
	if mcs.server != nil {
		mcs.server.Close()
	}
}

// GetCallbackURL 获取指定任务的回调URL
func (mcs *MockCallbackServer) GetCallbackURL(taskID string) string {
	return fmt.Sprintf("%s/callback/%s", mcs.server.URL, taskID)
}

// handleCallback 处理回调请求
func (mcs *MockCallbackServer) handleCallback(w http.ResponseWriter, r *http.Request) {
	// 从URL中提取taskID
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		http.Error(w, "Invalid callback URL", http.StatusBadRequest)
		return
	}
	taskID := parts[len(parts)-1]

	// 读取请求体
	body, _ := io.ReadAll(r.Body)
	defer r.Body.Close()

	// 获取请求头
	headers := make(map[string]string)
	for key, values := range r.Header {
		headers[key] = strings.Join(values, ", ")
	}

	mcs.mu.Lock()
	defer mcs.mu.Unlock()

	// 查找对应的场景
	scenario, exists := mcs.scenarios[taskID]
	if !exists {
		// 默认成功响应
		mcs.respondWithDefault(w, taskID, r.Method, headers, string(body))
		return
	}

	// 获取当前应该返回的响应
	if scenario.CurrentCall >= len(scenario.Responses) {
		// 超出预定义响应，返回最后一个响应
		scenario.CurrentCall = len(scenario.Responses) - 1
	}

	response := scenario.Responses[scenario.CurrentCall]
	scenario.CurrentCall++

	// 记录回调历史
	record := CallbackRecord{
		Timestamp:  time.Now(),
		URL:        r.URL.String(),
		Method:     r.Method,
		Headers:    headers,
		Body:       string(body),
		Response:   response,
		CallNumber: scenario.CurrentCall,
		TaskID:     taskID,
	}
	mcs.callHistory = append(mcs.callHistory, record)

	// 模拟延迟
	if response.Delay > 0 {
		time.Sleep(response.Delay)
	}

	// 模拟网络错误
	if response.ShouldFail {
		// 模拟连接错误，直接关闭连接
		if hijacker, ok := w.(http.Hijacker); ok {
			conn, _, _ := hijacker.Hijack()
			conn.Close()
			return
		}
	}

	// 返回响应
	w.WriteHeader(response.StatusCode)
	if response.Body != "" {
		w.Write([]byte(response.Body))
	}
}

// respondWithDefault 返回默认成功响应
func (mcs *MockCallbackServer) respondWithDefault(w http.ResponseWriter, taskID, method string, headers map[string]string, body string) {
	response := MockResponse{
		StatusCode: 200,
		Body:       `{"status":"success","message":"default response"}`,
		Delay:      0,
		ShouldFail: false,
	}

	record := CallbackRecord{
		Timestamp:  time.Now(),
		URL:        fmt.Sprintf("/callback/%s", taskID),
		Method:     method,
		Headers:    headers,
		Body:       body,
		Response:   response,
		CallNumber: 1,
		TaskID:     taskID,
	}
	mcs.callHistory = append(mcs.callHistory, record)

	w.WriteHeader(response.StatusCode)
	w.Write([]byte(response.Body))
}

// SetupSuccessOnFirstTry 设置一次成功场景
func (mcs *MockCallbackServer) SetupSuccessOnFirstTry(taskID string) {
	mcs.mu.Lock()
	defer mcs.mu.Unlock()

	mcs.scenarios[taskID] = &CallbackScenario{
		Name: "success_first_try",
		Responses: []MockResponse{
			{
				StatusCode: 200,
				Body:       `{"status":"success","message":"completed successfully"}`,
				Delay:      100 * time.Millisecond,
				ShouldFail: false,
			},
		},
		CurrentCall: 0,
	}
}

// SetupFailThenSuccess 设置先失败再成功场景
func (mcs *MockCallbackServer) SetupFailThenSuccess(taskID string) {
	mcs.mu.Lock()
	defer mcs.mu.Unlock()

	mcs.scenarios[taskID] = &CallbackScenario{
		Name: "fail_then_success",
		Responses: []MockResponse{
			{
				StatusCode: 500,
				Body:       `{"error":"temporary server error"}`,
				Delay:      50 * time.Millisecond,
				ShouldFail: false,
			},
			{
				StatusCode: 502,
				Body:       `{"error":"bad gateway"}`,
				Delay:      100 * time.Millisecond,
				ShouldFail: false,
			},
			{
				StatusCode: 200,
				Body:       `{"status":"success","message":"finally succeeded"}`,
				Delay:      80 * time.Millisecond,
				ShouldFail: false,
			},
		},
		CurrentCall: 0,
	}
}

// SetupTimeoutThenSuccess 设置超时后成功场景
func (mcs *MockCallbackServer) SetupTimeoutThenSuccess(taskID string) {
	mcs.mu.Lock()
	defer mcs.mu.Unlock()

	mcs.scenarios[taskID] = &CallbackScenario{
		Name: "timeout_then_success",
		Responses: []MockResponse{
			{
				StatusCode: 0,
				Body:       "",
				Delay:      0,
				ShouldFail: true, // 模拟网络超时
			},
			{
				StatusCode: 500,
				Body:       `{"error":"server error after timeout"}`,
				Delay:      100 * time.Millisecond,
				ShouldFail: false,
			},
			{
				StatusCode: 200,
				Body:       `{"status":"success","message":"recovered from timeout"}`,
				Delay:      50 * time.Millisecond,
				ShouldFail: false,
			},
		},
		CurrentCall: 0,
	}
}

// SetupEventualFailure 设置最终失败场景
func (mcs *MockCallbackServer) SetupEventualFailure(taskID string) {
	mcs.mu.Lock()
	defer mcs.mu.Unlock()

	mcs.scenarios[taskID] = &CallbackScenario{
		Name: "eventual_failure",
		Responses: []MockResponse{
			{
				StatusCode: 500,
				Body:       `{"error":"first failure"}`,
				Delay:      100 * time.Millisecond,
				ShouldFail: false,
			},
			{
				StatusCode: 502,
				Body:       `{"error":"second failure"}`,
				Delay:      150 * time.Millisecond,
				ShouldFail: false,
			},
			{
				StatusCode: 503,
				Body:       `{"error":"third failure"}`,
				Delay:      200 * time.Millisecond,
				ShouldFail: false,
			},
			{
				StatusCode: 500,
				Body:       `{"error":"final failure"}`,
				Delay:      100 * time.Millisecond,
				ShouldFail: false,
			},
		},
		CurrentCall: 0,
	}
}

// GetCallHistory 获取指定任务的回调历史
func (mcs *MockCallbackServer) GetCallHistory(taskID string) []CallbackRecord {
	mcs.mu.RLock()
	defer mcs.mu.RUnlock()

	var history []CallbackRecord
	for _, record := range mcs.callHistory {
		if record.TaskID == taskID {
			history = append(history, record)
		}
	}
	return history
}

// GetAllCallHistory 获取所有回调历史
func (mcs *MockCallbackServer) GetAllCallHistory() []CallbackRecord {
	mcs.mu.RLock()
	defer mcs.mu.RUnlock()

	// 返回副本
	history := make([]CallbackRecord, len(mcs.callHistory))
	copy(history, mcs.callHistory)
	return history
}

// ClearHistory 清空回调历史
func (mcs *MockCallbackServer) ClearHistory() {
	mcs.mu.Lock()
	defer mcs.mu.Unlock()

	mcs.callHistory = make([]CallbackRecord, 0)
}

// ClearScenarios 清空所有场景
func (mcs *MockCallbackServer) ClearScenarios() {
	mcs.mu.Lock()
	defer mcs.mu.Unlock()

	mcs.scenarios = make(map[string]*CallbackScenario)
}
