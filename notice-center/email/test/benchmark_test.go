package test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"email-service-api/internal/config"
	"email-service-api/internal/handler/email"
	"email-service-api/internal/svc"
	"email-service-api/internal/types"
	"email-service/shared/model"

	"github.com/stretchr/testify/require"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/rest"
	_ "github.com/mattn/go-sqlite3"
)

// BenchmarkSendEmail 邮件发送性能基准测试
func BenchmarkSendEmail(b *testing.B) {
	serviceCtx := setupBenchmarkService(b)
	handler := email.NewSendEmailHandler(serviceCtx)

	req := &types.SendEmailRequest{
		To:          []string{"benchmark@example.com"},
		Subject:     "Benchmark Test Email",
		Content:     "This is a benchmark test email content",
		ContentType: "html",
		Priority:    3,
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, err := handler.SendEmail(req)
			if err != nil {
				b.Fatalf("SendEmail failed: %v", err)
			}
		}
	})
}

// BenchmarkSendEmailWithTemplate 带模板的邮件发送性能测试
func BenchmarkSendEmailWithTemplate(b *testing.B) {
	serviceCtx := setupBenchmarkService(b)
	handler := email.NewSendEmailHandler(serviceCtx)

	req := &types.SendEmailRequest{
		To:          []string{"benchmark@example.com"},
		Subject:     "Hello {{.name}}",
		Content:     "Dear {{.name}}, your order {{.order_id}} is ready!",
		ContentType: "html",
		Priority:    3,
		Template: &types.TemplateConfig{
			TemplateId: "benchmark-template",
			Variables: map[string]string{
				"name":     "John Doe",
				"order_id": "12345",
			},
		},
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, err := handler.SendEmail(req)
			if err != nil {
				b.Fatalf("SendEmail with template failed: %v", err)
			}
		}
	})
}

// BenchmarkSendEmailWithAttachments 带附件的邮件发送性能测试
func BenchmarkSendEmailWithAttachments(b *testing.B) {
	serviceCtx := setupBenchmarkService(b)
	handler := email.NewSendEmailHandler(serviceCtx)

	// 创建测试附件（1KB大小）
	attachmentContent := make([]byte, 1024)
	for i := range attachmentContent {
		attachmentContent[i] = byte(i % 256)
	}

	req := &types.SendEmailRequest{
		To:          []string{"benchmark@example.com"},
		Subject:     "Benchmark Test Email with Attachment",
		Content:     "This email contains an attachment",
		ContentType: "html",
		Priority:    3,
		Attachments: []types.AttachmentConfig{
			{
				FileName:    "test.bin",
				ContentType: "application/octet-stream",
				Content:     string(attachmentContent),
				Size:        int64(len(attachmentContent)),
			},
		},
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, err := handler.SendEmail(req)
			if err != nil {
				b.Fatalf("SendEmail with attachments failed: %v", err)
			}
		}
	})
}

// BenchmarkGetTaskDetail 任务详情查询性能测试
func BenchmarkGetTaskDetail(b *testing.B) {
	serviceCtx := setupBenchmarkService(b)
	
	// 预先创建一些测试任务
	taskIds := make([]string, 100)
	for i := 0; i < 100; i++ {
		task := &model.EmailTasks{
			Id:          generateTaskId(i),
			ToAddresses: `["benchmark@example.com"]`,
			Subject:     "Benchmark Task",
			Content:     "Benchmark Content",
			ContentType: "html",
			Priority:    3,
			Status:      "pending",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		
		_, err := serviceCtx.EmailTasksModel.Insert(context.Background(), task)
		require.NoError(b, err)
		taskIds[i] = task.Id
	}

	handler := email.NewGetTaskDetailHandler(serviceCtx)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			taskId := taskIds[i%len(taskIds)]
			_, err := handler.GetTaskDetail(taskId)
			if err != nil {
				b.Fatalf("GetTaskDetail failed: %v", err)
			}
			i++
		}
	})
}

// BenchmarkTaskCallback 任务回调性能测试
func BenchmarkTaskCallback(b *testing.B) {
	serviceCtx := setupBenchmarkService(b)
	
	// 预先创建一些测试任务
	taskIds := make([]string, 100)
	for i := 0; i < 100; i++ {
		task := &model.EmailTasks{
			Id:          generateTaskId(i),
			ToAddresses: `["benchmark@example.com"]`,
			Subject:     "Benchmark Task",
			Content:     "Benchmark Content",
			ContentType: "html",
			Priority:    3,
			Status:      "pending",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		
		_, err := serviceCtx.EmailTasksModel.Insert(context.Background(), task)
		require.NoError(b, err)
		taskIds[i] = task.Id
	}

	handler := email.NewTaskCallbackHandler(serviceCtx)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			taskId := taskIds[i%len(taskIds)]
			req := &types.CallbackRequest{
				TaskId: taskId,
				Data: map[string]interface{}{
					"task_id":      taskId,
					"to":           []string{"benchmark@example.com"},
					"subject":      "Benchmark Task",
					"content":      "Benchmark Content",
					"content_type": "html",
					"priority":     3,
				},
			}
			
			_, err := handler.TaskCallback(req)
			if err != nil {
				b.Fatalf("TaskCallback failed: %v", err)
			}
			i++
		}
	})
}

// BenchmarkConcurrentOperations 并发操作性能测试
func BenchmarkConcurrentOperations(b *testing.B) {
	serviceCtx := setupBenchmarkService(b)
	sendHandler := email.NewSendEmailHandler(serviceCtx)
	detailHandler := email.NewGetTaskDetailHandler(serviceCtx)
	callbackHandler := email.NewTaskCallbackHandler(serviceCtx)

	// 预先创建一些任务用于查询
	taskIds := make([]string, 50)
	for i := 0; i < 50; i++ {
		task := &model.EmailTasks{
			Id:          generateTaskId(i),
			ToAddresses: `["benchmark@example.com"]`,
			Subject:     "Benchmark Task",
			Content:     "Benchmark Content",
			ContentType: "html",
			Priority:    3,
			Status:      "pending",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		
		_, err := serviceCtx.EmailTasksModel.Insert(context.Background(), task)
		require.NoError(b, err)
		taskIds[i] = task.Id
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			operation := i % 3
			switch operation {
			case 0: // 发送邮件
				req := &types.SendEmailRequest{
					To:          []string{"benchmark@example.com"},
					Subject:     "Concurrent Test Email",
					Content:     "Concurrent test content",
					ContentType: "html",
					Priority:    3,
				}
				_, err := sendHandler.SendEmail(req)
				if err != nil {
					b.Fatalf("SendEmail failed: %v", err)
				}
				
			case 1: // 查询任务详情
				taskId := taskIds[i%len(taskIds)]
				_, err := detailHandler.GetTaskDetail(taskId)
				if err != nil {
					b.Fatalf("GetTaskDetail failed: %v", err)
				}
				
			case 2: // 任务回调
				taskId := taskIds[i%len(taskIds)]
				req := &types.CallbackRequest{
					TaskId: taskId,
					Data: map[string]interface{}{
						"task_id": taskId,
					},
				}
				_, err := callbackHandler.TaskCallback(req)
				if err != nil {
					b.Fatalf("TaskCallback failed: %v", err)
				}
			}
			i++
		}
	})
}

// setupBenchmarkService 设置基准测试服务
func setupBenchmarkService(b *testing.B) *svc.ServiceContext {
	// 创建内存数据库
	db, err := sql.Open("sqlite3", ":memory:")
	require.NoError(b, err)

	// 创建测试表
	err = createTestTables(db)
	require.NoError(b, err)

	// 创建服务配置
	cfg := config.Config{
		RestConf: rest.RestConf{
			Host: "localhost",
			Port: 0,
		},
	}

	// 创建服务上下文
	sqlxConn := sqlx.NewSqlConnFromDB(db)
	return &svc.ServiceContext{
		Config:             cfg,
		DB:                 db,
		EmailTasksModel:    model.NewEmailTasksModel(sqlxConn),
		EmailAccountsModel: model.NewEmailAccountsModel(sqlxConn),
	}
}

// generateTaskId 生成任务ID
func generateTaskId(index int) string {
	return "benchmark-task-" + time.Now().Format("20060102150405") + "-" + string(rune(index))
}

// BenchmarkMemoryUsage 内存使用测试
func BenchmarkMemoryUsage(b *testing.B) {
	serviceCtx := setupBenchmarkService(b)
	handler := email.NewSendEmailHandler(serviceCtx)

	// 创建大量邮件请求来测试内存使用
	requests := make([]*types.SendEmailRequest, 1000)
	for i := 0; i < 1000; i++ {
		requests[i] = &types.SendEmailRequest{
			To:          []string{"memory-test@example.com"},
			Subject:     "Memory Test Email",
			Content:     "This is a memory usage test email with some content",
			ContentType: "html",
			Priority:    3,
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := requests[i%len(requests)]
		_, err := handler.SendEmail(req)
		if err != nil {
			b.Fatalf("SendEmail failed: %v", err)
		}
	}
}
