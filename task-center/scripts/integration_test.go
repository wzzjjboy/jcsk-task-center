package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// TestClient 测试客户端
type TestClient struct {
	baseURL string
	client  *http.Client
}

// TaskRequest 任务请求
type TaskRequest struct {
	BusinessID  string            `json:"business_id"`
	CallbackURL string            `json:"callback_url"`
	Method      string            `json:"method"`
	Headers     map[string]string `json:"headers,omitempty"`
	Body        string            `json:"body,omitempty"`
	MaxRetries  int               `json:"max_retries"`
	RetryDelay  int               `json:"retry_delay"`
}

// TaskResponse 任务响应
type TaskResponse struct {
	TaskID string `json:"task_id"`
	Status string `json:"status"`
}

// NewTestClient 创建测试客户端
func NewTestClient(baseURL string) *TestClient {
	return &TestClient{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// CreateTask 创建任务
func (c *TestClient) CreateTask(req *TaskRequest) (*TaskResponse, error) {
	data, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	resp, err := c.client.Post(c.baseURL+"/api/v1/tasks", "application/json", bytes.NewBuffer(data))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	var taskResp TaskResponse
	if err := json.Unmarshal(body, &taskResp); err != nil {
		return nil, err
	}

	return &taskResp, nil
}

// GetTask 获取任务
func (c *TestClient) GetTask(taskID string) (map[string]interface{}, error) {
	resp, err := c.client.Get(c.baseURL + "/api/v1/tasks/" + taskID)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// GetHealthCheck 健康检查
func (c *TestClient) GetHealthCheck() error {
	resp, err := c.client.Get(c.baseURL + "/api/v1/health")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// GetMetrics 获取指标
func (c *TestClient) GetMetrics() (map[string]interface{}, error) {
	resp, err := c.client.Get(c.baseURL + "/api/v1/metrics")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// GetPrometheusMetrics 获取Prometheus指标
func (c *TestClient) GetPrometheusMetrics() (string, error) {
	resp, err := c.client.Get(c.baseURL + "/api/v1/prometheus")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	return string(body), nil
}

// runIntegrationTests 运行集成测试
func runIntegrationTests() error {
	baseURL := "http://localhost:8888"
	client := NewTestClient(baseURL)

	fmt.Println("🚀 开始集成测试...")

	// 1. 健康检查测试
	fmt.Println("1. 测试健康检查...")
	if err := client.GetHealthCheck(); err != nil {
		return fmt.Errorf("健康检查失败: %v", err)
	}
	fmt.Println("✅ 健康检查通过")

	// 2. 指标接口测试
	fmt.Println("2. 测试指标接口...")
	metrics, err := client.GetMetrics()
	if err != nil {
		return fmt.Errorf("获取指标失败: %v", err)
	}
	fmt.Printf("✅ 指标接口正常，获取到 %d 个指标字段\n", len(metrics))

	// 3. Prometheus指标测试
	fmt.Println("3. 测试Prometheus指标...")
	promMetrics, err := client.GetPrometheusMetrics()
	if err != nil {
		return fmt.Errorf("获取Prometheus指标失败: %v", err)
	}
	fmt.Printf("✅ Prometheus指标正常，响应长度: %d\n", len(promMetrics))

	// 4. 创建任务测试
	fmt.Println("4. 测试创建任务...")
	taskReq := &TaskRequest{
		BusinessID:  "test_business_001",
		CallbackURL: "https://httpbin.org/post",
		Method:      "POST",
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
		Body:       `{"test": "integration_test", "timestamp": "` + time.Now().Format(time.RFC3339) + `"}`,
		MaxRetries: 3,
		RetryDelay: 5,
	}

	taskResp, err := client.CreateTask(taskReq)
	if err != nil {
		return fmt.Errorf("创建任务失败: %v", err)
	}
	fmt.Printf("✅ 任务创建成功，任务ID: %s\n", taskResp.TaskID)

	// 5. 查询任务测试
	fmt.Println("5. 测试查询任务...")
	time.Sleep(2 * time.Second) // 等待任务处理
	
	taskInfo, err := client.GetTask(taskResp.TaskID)
	if err != nil {
		return fmt.Errorf("查询任务失败: %v", err)
	}
	fmt.Printf("✅ 任务查询成功，状态: %v\n", taskInfo["status"])

	// 6. 等待任务执行完成
	fmt.Println("6. 等待任务执行...")
	maxWait := 30 * time.Second
	start := time.Now()
	
	for time.Since(start) < maxWait {
		taskInfo, err := client.GetTask(taskResp.TaskID)
		if err != nil {
			return fmt.Errorf("查询任务状态失败: %v", err)
		}
		
		status := taskInfo["status"].(string)
		fmt.Printf("   任务状态: %s\n", status)
		
		if status == "completed" || status == "failed" {
			fmt.Printf("✅ 任务执行完成，最终状态: %s\n", status)
			break
		}
		
		time.Sleep(3 * time.Second)
	}

	// 7. 再次检查指标
	fmt.Println("7. 检查执行后的指标...")
	finalMetrics, err := client.GetMetrics()
	if err != nil {
		return fmt.Errorf("获取最终指标失败: %v", err)
	}
	fmt.Printf("✅ 最终指标获取成功，字段数: %d\n", len(finalMetrics))

	fmt.Println("🎉 所有集成测试通过！")
	return nil
}

func main() {
	logx.DisableStat()
	
	// 检查服务是否运行
	fmt.Println("检查服务状态...")
	client := NewTestClient("http://localhost:8888")
	
	// 等待服务启动
	maxRetries := 10
	for i := 0; i < maxRetries; i++ {
		if err := client.GetHealthCheck(); err == nil {
			break
		}
		if i == maxRetries-1 {
			fmt.Println("❌ 服务未启动，请先启动服务")
			fmt.Println("启动命令: ./bin/callback-task-system -f etc/callbacktasksystemapi.yaml")
			os.Exit(1)
		}
		fmt.Printf("等待服务启动... (%d/%d)\n", i+1, maxRetries)
		time.Sleep(2 * time.Second)
	}

	// 运行测试
	if err := runIntegrationTests(); err != nil {
		fmt.Printf("❌ 集成测试失败: %v\n", err)
		os.Exit(1)
	}
}
