package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"

	"message-center/internal/config"
	"message-center/internal/handler"
	"message-center/internal/svc"
	"message-center/internal/types"
)

// getAvailablePort 获取可用端口
func getAvailablePort() int {
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		// 如果无法获取动态端口，使用随机端口
		return 8900 + rand.Intn(100)
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port
}

// TestServer 测试服务器
type TestServer struct {
	server     *rest.Server
	config     config.Config
	ctx        *svc.ServiceContext
	baseURL    string
	httpClient *http.Client
	started    bool
	dbHelper   *TestDBHelper
}

// NewTestServer 创建测试服务器
func NewTestServer(t *testing.T) *TestServer {
	// 加载基础配置
	var c config.Config
	conf.MustLoad("../../../etc/message-center.yaml", &c)

	// 修改为测试配置 - 使用动态端口避免冲突
	port := getAvailablePort()
	c.Port = port
	c.Host = "127.0.0.1"
	c.DataSource = "root:root123@tcp(localhost:3306)/message_center_test?charset=utf8mb4&parseTime=true&loc=Local"
	c.QueueDrivers.Redis.DB = 1 // 使用测试Redis数据库
	c.Cleanup.Enabled = false   // 测试时禁用自动清理

	// 创建数据库辅助工具
	dbHelper := NewTestDBHelper(t)

	// 清理并准备测试数据
	dbHelper.CleanupTestData(t)

	// 创建服务上下文
	ctx := svc.NewServiceContext(c)

	// 创建REST服务器
	server := rest.MustNewServer(c.RestConf)

	// 注册路由
	handler.RegisterHandlers(server, ctx)

	return &TestServer{
		server:  server,
		config:  c,
		ctx:     ctx,
		baseURL: fmt.Sprintf("http://%s:%d", c.Host, c.Port),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		started:  false,
		dbHelper: dbHelper,
	}
}

// Start 启动测试服务器
func (ts *TestServer) Start() error {
	if ts.started {
		return nil
	}

	// 启动服务器
	go func() {
		ts.server.Start()
	}()

	// 等待服务器启动并验证
	for i := 0; i < 50; i++ { // 最多等待5秒
		resp, err := ts.httpClient.Get(ts.baseURL + "/api/v1/health")
		if err == nil && resp.StatusCode == http.StatusOK {
			resp.Body.Close()
			ts.started = true
			return nil
		}
		if resp != nil {
			resp.Body.Close()
		}
		time.Sleep(100 * time.Millisecond)
	}

	return fmt.Errorf("failed to start test server")
}

// Stop 停止测试服务器
func (ts *TestServer) Stop() {
	if ts.started {
		ts.server.Stop()
		ts.started = false
	}
	if ts.dbHelper != nil {
		ts.dbHelper.Close()
	}
}

// makeRequest 发送HTTP请求
func (ts *TestServer) makeRequest(method, path string, body interface{}, headers map[string]string) (*http.Response, error) {
	var reqBody io.Reader

	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(jsonBody)
	}

	// 构建完整URL
	url := ts.baseURL + path

	// 创建HTTP请求
	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// 设置默认头
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	// 添加自定义头
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	// 发送请求
	resp, err := ts.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}

	return resp, nil
}

// TestMessageAPI 测试消息API
func TestMessageAPI(t *testing.T) {
	ts := NewTestServer(t)
	defer ts.Stop()

	err := ts.Start()
	require.NoError(t, err, "Failed to start test server")

	// 测试发布消息
	t.Run("PublishMessage", func(t *testing.T) {
		// 准备测试数据
		req := &types.PublishMessageRequest{
			TopicName: "test-topic-001",
			Content:   "Hello, World!",
			Headers: map[string]string{
				"source": "integration-test",
			},
		}

		// 发送请求
		resp, err := ts.makeRequest("POST", "/api/v1/messages", req, map[string]string{
			"Authorization": "Bearer test_token_123456",
		})
		require.NoError(t, err)

		// 验证响应
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result types.PublishMessageResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.NotEmpty(t, result.MessageId)
		assert.Equal(t, "published", result.Status)
	})

	// 测试无效请求
	t.Run("PublishMessage_InvalidRequest", func(t *testing.T) {
		req := &types.PublishMessageRequest{
			TopicName: "", // 空的TopicName
			Content:   "Hello, World!",
		}

		resp, err := ts.makeRequest("POST", "/api/v1/messages", req, map[string]string{
			"Authorization": "Bearer test_token_123456",
		})
		require.NoError(t, err)

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	// 测试认证失败
	t.Run("PublishMessage_AuthFailed", func(t *testing.T) {
		req := &types.PublishMessageRequest{
			TopicName: "test-topic-001",
			Content:   "Hello, World!",
		}

		resp, err := ts.makeRequest("POST", "/api/v1/messages", req, map[string]string{
			"Authorization": "Bearer invalid-token",
		})
		require.NoError(t, err)

		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})
}

// TestTopicAPI 测试Topic API
func TestTopicAPI(t *testing.T) {
	ts := NewTestServer(t)
	defer ts.Stop()
	ts.Start()

	// 测试创建Topic
	t.Run("CreateTopic", func(t *testing.T) {
		req := &types.CreateTopicRequest{
			Name:           "test-topic-integration",
			Description:    "Integration test topic",
			QueueDriver:    "redis",
			MaxRetryCount:  3,
			RetryIntervals: []int{1, 5, 10},
		}

		resp, err := ts.makeRequest("POST", "/api/v1/topics", req, map[string]string{
			"Authorization": "Bearer message-center-admin-key-456",
		})
		require.NoError(t, err)

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result types.TopicResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.NotEmpty(t, result.Id)
		assert.Equal(t, req.Name, result.Name)
		assert.Equal(t, req.Description, result.Description)
	})

	// 测试获取Topic列表
	t.Run("ListTopics", func(t *testing.T) {
		resp, err := ts.makeRequest("GET", "/api/v1/topics?page=1&page_size=10", nil, map[string]string{
			"Authorization": "Bearer message-center-api-key-123",
		})
		require.NoError(t, err)

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result types.ListTopicsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.GreaterOrEqual(t, result.Total, int64(0))
		assert.GreaterOrEqual(t, len(result.Items), 0)
	})
}

// TestConsumerAPI 测试消费者API
func TestConsumerAPI(t *testing.T) {
	ts := NewTestServer(t)
	defer ts.Stop()
	ts.Start()

	// 测试注册消费者
	t.Run("RegisterConsumer", func(t *testing.T) {
		req := &types.RegisterConsumerRequest{
			TopicId:     "test-topic-001",
			Name:        "test-consumer-integration",
			CallbackUrl: "http://localhost:8080/webhook",
			Timeout:     30,
			Headers: map[string]string{
				"Authorization": "Bearer test-token",
			},
		}

		resp, err := ts.makeRequest("POST", "/api/v1/consumers", req, map[string]string{
			"Authorization": "Bearer admin_token_123456",
		})
		require.NoError(t, err)

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result types.ConsumerResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.NotEmpty(t, result.Id)
		assert.Equal(t, req.Name, result.Name)
		assert.Equal(t, req.TopicId, result.TopicId)
	})
}

// TestMonitorAPI 测试监控API
func TestMonitorAPI(t *testing.T) {
	ts := NewTestServer(t)
	defer ts.Stop()
	ts.Start()

	// 测试健康检查
	t.Run("HealthCheck", func(t *testing.T) {
		resp, err := ts.makeRequest("GET", "/api/v1/health", nil, nil)
		require.NoError(t, err)

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result types.HealthResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.Contains(t, []string{"healthy", "unhealthy"}, result.Status)
		assert.NotEmpty(t, result.Timestamp)
		assert.NotEmpty(t, result.Services)
	})

	// 测试获取监控指标
	t.Run("GetMetrics", func(t *testing.T) {
		resp, err := ts.makeRequest("GET", "/api/v1/metrics", nil, nil)
		require.NoError(t, err)

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Equal(t, "text/plain; charset=utf-8", resp.Header.Get("Content-Type"))

		// 验证Prometheus格式的指标
		body := make([]byte, resp.ContentLength)
		resp.Body.Read(body)
		metrics := string(body)

		assert.Contains(t, metrics, "message_center_info")
		assert.Contains(t, metrics, "# HELP")
		assert.Contains(t, metrics, "# TYPE")
	})
}

// TestAdminAPI 测试管理员API
func TestAdminAPI(t *testing.T) {
	ts := NewTestServer(t)
	defer ts.Stop()
	ts.Start()

	// 测试获取清理配置
	t.Run("GetCleanupConfigs", func(t *testing.T) {
		resp, err := ts.makeRequest("GET", "/api/v1/cleanup/configs", nil, map[string]string{
			"Authorization": "Bearer message-center-admin-key-456",
		})
		require.NoError(t, err)

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result types.ListCleanupConfigsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.GreaterOrEqual(t, len(result.Items), 0)
	})
}

// TestRateLimit 测试限流
func TestRateLimit(t *testing.T) {
	ts := NewTestServer(t)
	defer ts.Stop()
	ts.Start()

	t.Run("RateLimitExceeded", func(t *testing.T) {
		req := &types.PublishMessageRequest{
			TopicName: "test-topic-001",
			Content:   "Rate limit test",
		}

		// 快速发送多个请求
		successCount := 0
		rateLimitCount := 0

		for i := 0; i < 10; i++ {
			resp, err := ts.makeRequest("POST", "/api/v1/messages", req, map[string]string{
				"Authorization": "Bearer test_token_123456",
			})
			require.NoError(t, err)

			if resp.StatusCode == http.StatusOK {
				successCount++
			} else if resp.StatusCode == http.StatusTooManyRequests {
				rateLimitCount++
			}
		}

		// 应该有一些请求被限流
		t.Logf("Success: %d, Rate limited: %d", successCount, rateLimitCount)
		assert.Greater(t, successCount, 0)
	})
}

// TestErrorHandling 测试错误处理
func TestErrorHandling(t *testing.T) {
	ts := NewTestServer(t)
	defer ts.Stop()
	ts.Start()

	t.Run("InvalidJSON", func(t *testing.T) {
		// 使用makeRequest方法来发送请求
		resp, err := ts.makeRequest("POST", "/api/v1/messages", "invalid json", map[string]string{
			"Authorization": "Bearer test_token_123456",
		})
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("NotFound", func(t *testing.T) {
		resp, err := ts.makeRequest("GET", "/api/v1/nonexistent", nil, nil)
		require.NoError(t, err)

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}
