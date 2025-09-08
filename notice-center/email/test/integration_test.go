package test

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"email-service-api/internal/config"
	"email-service-api/internal/handler/email"
	"email-service-api/internal/svc"
	"email-service-api/internal/types"
	"email-service/shared/database"
	"email-service/shared/model"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/rest"
)

// TestEmailServiceIntegration 邮件服务集成测试
func TestEmailServiceIntegration(t *testing.T) {
	// 跳过集成测试，除非设置了环境变量
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// 设置测试配置
	cfg := config.Config{
		RestConf: rest.RestConf{
			Host: "localhost",
			Port: 0, // 使用随机端口
		},
	}

	// 创建内存数据库连接（用于测试）
	db, err := sql.Open("sqlite3", ":memory:")
	require.NoError(t, err)
	defer db.Close()

	// 创建测试表
	err = createTestTables(db)
	require.NoError(t, err)

	// 创建服务上下文
	sqlxConn := sqlx.NewSqlConnFromDB(db)
	serviceCtx := &svc.ServiceContext{
		Config:             cfg,
		DB:                 db,
		EmailTasksModel:    model.NewEmailTasksModel(sqlxConn),
		EmailAccountsModel: model.NewEmailAccountsModel(sqlxConn),
	}

	t.Run("SendEmail API Test", func(t *testing.T) {
		// 创建测试请求
		req := &types.SendEmailRequest{
			To:          []string{"test@example.com"},
			Subject:     "Integration Test Email",
			Content:     "This is a test email from integration test",
			ContentType: "html",
			Priority:    3,
		}

		// 创建handler
		handler := email.NewSendEmailHandler(serviceCtx)

		// 执行请求
		resp, err := handler.SendEmail(req)
		require.NoError(t, err)
		assert.NotNil(t, resp)
		assert.NotEmpty(t, resp.TaskId)
		assert.Equal(t, "pending", resp.Status)
		assert.Equal(t, "Email task created successfully", resp.Message)

		// 验证任务是否保存到数据库
		task, err := serviceCtx.EmailTasksModel.FindOne(context.Background(), resp.TaskId)
		require.NoError(t, err)
		assert.Equal(t, resp.TaskId, task.Id)
		assert.Equal(t, "pending", task.Status)
	})

	t.Run("GetTaskDetail API Test", func(t *testing.T) {
		// 首先创建一个任务
		taskId := "test-task-" + time.Now().Format("20060102150405")
		task := &model.EmailTasks{
			Id:          taskId,
			ToAddresses: `["test@example.com"]`,
			Subject:     "Test Task",
			Content:     "Test Content",
			ContentType: "html",
			Priority:    3,
			Status:      "pending",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		_, err := serviceCtx.EmailTasksModel.Insert(context.Background(), task)
		require.NoError(t, err)

		// 创建handler
		handler := email.NewGetTaskDetailHandler(serviceCtx)

		// 执行请求
		resp, err := handler.GetTaskDetail(taskId)
		require.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, taskId, resp.TaskId)
		assert.Equal(t, "pending", resp.Status)
	})

	t.Run("TaskCallback API Test", func(t *testing.T) {
		// 首先创建一个任务
		taskId := "callback-task-" + time.Now().Format("20060102150405")
		task := &model.EmailTasks{
			Id:          taskId,
			ToAddresses: `["test@example.com"]`,
			Subject:     "Callback Test Task",
			Content:     "Callback Test Content",
			ContentType: "html",
			Priority:    3,
			Status:      "pending",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		_, err := serviceCtx.EmailTasksModel.Insert(context.Background(), task)
		require.NoError(t, err)

		// 创建回调请求
		callbackReq := &types.CallbackRequest{
			TaskId: taskId,
			Data: map[string]interface{}{
				"task_id":      taskId,
				"to":           []string{"test@example.com"},
				"subject":      "Callback Test Task",
				"content":      "Callback Test Content",
				"content_type": "html",
				"priority":     3,
			},
		}

		// 创建handler
		handler := email.NewTaskCallbackHandler(serviceCtx)

		// 执行回调
		resp, err := handler.TaskCallback(callbackReq)
		require.NoError(t, err)
		assert.NotNil(t, resp)
		assert.True(t, resp.Success)
		assert.Equal(t, taskId, resp.TaskId)
	})
}

// TestEmailServiceHTTP HTTP接口集成测试
func TestEmailServiceHTTP(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping HTTP integration test in short mode")
	}

	// 创建测试服务器
	server := createTestServer(t)
	defer server.Close()

	t.Run("POST /api/v1/email/send", func(t *testing.T) {
		reqBody := map[string]interface{}{
			"to":           []string{"test@example.com"},
			"subject":      "HTTP Test Email",
			"content":      "This is a test email via HTTP",
			"content_type": "html",
			"priority":     3,
		}

		jsonBody, _ := json.Marshal(reqBody)
		resp, err := http.Post(server.URL+"/api/v1/email/send", "application/json", strings.NewReader(string(jsonBody)))
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response types.SendEmailResponse
		err = json.NewDecoder(resp.Body).Decode(&response)
		require.NoError(t, err)
		assert.NotEmpty(t, response.TaskId)
		assert.Equal(t, "pending", response.Status)
	})

	t.Run("GET /api/v1/health", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/api/v1/health")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response types.HealthResponse
		err = json.NewDecoder(resp.Body).Decode(&response)
		require.NoError(t, err)
		assert.Equal(t, "ok", response.Status)
	})
}

// TestEmailServicePerformance 性能测试
func TestEmailServicePerformance(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	// 设置测试配置
	cfg := config.Config{
		RestConf: rest.RestConf{
			Host: "localhost",
			Port: 0,
		},
	}

	// 创建内存数据库
	db, err := sql.Open("sqlite3", ":memory:")
	require.NoError(t, err)
	defer db.Close()

	err = createTestTables(db)
	require.NoError(t, err)

	sqlxConn := sqlx.NewSqlConnFromDB(db)
	serviceCtx := &svc.ServiceContext{
		Config:             cfg,
		DB:                 db,
		EmailTasksModel:    model.NewEmailTasksModel(sqlxConn),
		EmailAccountsModel: model.NewEmailAccountsModel(sqlxConn),
	}

	handler := email.NewSendEmailHandler(serviceCtx)

	t.Run("Concurrent Email Sending", func(t *testing.T) {
		concurrency := 10
		emailsPerGoroutine := 10
		totalEmails := concurrency * emailsPerGoroutine

		start := time.Now()
		results := make(chan error, totalEmails)

		// 启动并发goroutines
		for i := 0; i < concurrency; i++ {
			go func(routineID int) {
				for j := 0; j < emailsPerGoroutine; j++ {
					req := &types.SendEmailRequest{
						To:          []string{"test@example.com"},
						Subject:     "Performance Test Email",
						Content:     "This is a performance test email",
						ContentType: "html",
						Priority:    3,
					}

					_, err := handler.SendEmail(req)
					results <- err
				}
			}(i)
		}

		// 收集结果
		var errors []error
		for i := 0; i < totalEmails; i++ {
			if err := <-results; err != nil {
				errors = append(errors, err)
			}
		}

		duration := time.Since(start)
		throughput := float64(totalEmails) / duration.Seconds()

		t.Logf("Processed %d emails in %v", totalEmails, duration)
		t.Logf("Throughput: %.2f emails/second", throughput)
		t.Logf("Errors: %d/%d", len(errors), totalEmails)

		// 验证性能指标
		assert.Less(t, len(errors), totalEmails/10, "Error rate should be less than 10%")
		assert.Greater(t, throughput, 50.0, "Throughput should be at least 50 emails/second")
	})
}

// createTestServer 创建测试服务器
func createTestServer(t *testing.T) *httptest.Server {
	// 创建内存数据库
	db, err := sql.Open("sqlite3", ":memory:")
	require.NoError(t, err)

	err = createTestTables(db)
	require.NoError(t, err)

	// 创建服务上下文
	cfg := config.Config{
		RestConf: rest.RestConf{
			Host: "localhost",
			Port: 0,
		},
	}

	sqlxConn := sqlx.NewSqlConnFromDB(db)
	serviceCtx := &svc.ServiceContext{
		Config:             cfg,
		DB:                 db,
		EmailTasksModel:    model.NewEmailTasksModel(sqlxConn),
		EmailAccountsModel: model.NewEmailAccountsModel(sqlxConn),
	}

	// 创建路由
	mux := http.NewServeMux()

	// 注册邮件发送接口
	mux.HandleFunc("/api/v1/email/send", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req types.SendEmailRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		handler := email.NewSendEmailHandler(serviceCtx)
		resp, err := handler.SendEmail(&req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	// 注册健康检查接口
	mux.HandleFunc("/api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		resp := types.HealthResponse{
			Status:    "ok",
			Timestamp: time.Now().Format(time.RFC3339),
			Version:   "test",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	return httptest.NewServer(mux)
}

// createTestTables 创建测试表
func createTestTables(db *sql.DB) error {
	// 创建邮件任务表
	_, err := db.Exec(`
		CREATE TABLE email_tasks (
			id TEXT PRIMARY KEY,
			to_addresses TEXT NOT NULL,
			cc_addresses TEXT,
			bcc_addresses TEXT,
			subject TEXT NOT NULL,
			content TEXT NOT NULL,
			content_type TEXT DEFAULT 'html',
			template_config TEXT,
			attachments TEXT,
			priority INTEGER DEFAULT 3,
			status TEXT DEFAULT 'pending',
			platform TEXT,
			account_id TEXT,
			delay_time DATETIME,
			retry_count INTEGER DEFAULT 0,
			max_retry INTEGER DEFAULT 3,
			error_message TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return err
	}

	// 创建邮件账号表
	_, err = db.Exec(`
		CREATE TABLE email_accounts (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			platform TEXT NOT NULL,
			host TEXT NOT NULL,
			port INTEGER NOT NULL,
			username TEXT NOT NULL,
			password TEXT NOT NULL,
			enable_ssl BOOLEAN DEFAULT TRUE,
			weight INTEGER DEFAULT 50,
			max_per_hour INTEGER DEFAULT 100,
			status TEXT DEFAULT 'active',
			suspend_until DATETIME,
			suspend_count INTEGER DEFAULT 0,
			config TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	return err
}
