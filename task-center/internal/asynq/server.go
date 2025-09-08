package asynq

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"task-center/internal/config"
	"task-center/internal/executor"
	"task-center/internal/model"
	"task-center/internal/repository"

	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/logx"
)

// AsynqServer Asynq服务器包装器
type AsynqServer struct {
	server   *asynq.Server
	mux      *asynq.ServeMux
	config   config.AsynqConfig
	taskRepo repository.TaskRepository
	logRepo  repository.ExecutionLogRepository
	executor executor.CallbackExecutor
}

// NewAsynqServer 创建Asynq服务器
func NewAsynqServer(
	redisClient *redis.Client,
	cfg config.AsynqConfig,
	taskRepo repository.TaskRepository,
	logRepo repository.ExecutionLogRepository,
) *AsynqServer {
	// 创建Redis连接选项
	redisOpt := asynq.RedisClientOpt{
		Addr:     redisClient.Options().Addr,
		Password: redisClient.Options().Password,
		DB:       redisClient.Options().DB,
	}

	// 创建Asynq服务器
	server := asynq.NewServer(redisOpt, asynq.Config{
		Concurrency: cfg.Concurrency,
		Queues:      cfg.Queues,
		ErrorHandler: asynq.ErrorHandlerFunc(func(ctx context.Context, task *asynq.Task, err error) {
			logx.Errorf("Task failed: %s, error: %v", task.Type(), err)
		}),
		Logger: &asynqLogger{},
	})

	// 创建多路复用器
	mux := asynq.NewServeMux()

	// 创建回调执行器
	callbackExecutor := executor.NewCallbackExecutor()

	return &AsynqServer{
		server:   server,
		mux:      mux,
		config:   cfg,
		taskRepo: taskRepo,
		logRepo:  logRepo,
		executor: callbackExecutor,
	}
}

// RegisterHandlers 注册任务处理器
func (s *AsynqServer) RegisterHandlers() {
	s.mux.HandleFunc(TypeCallbackTask, s.HandleCallbackTask)
}

// Start 启动服务器
func (s *AsynqServer) Start() error {
	s.RegisterHandlers()
	logx.Info("Starting Asynq server...")
	return s.server.Start(s.mux)
}

// Stop 停止服务器
func (s *AsynqServer) Stop() {
	logx.Info("Stopping Asynq server...")
	s.server.Stop()
	s.server.Shutdown()
}

// HandleCallbackTask 处理回调任务
func (s *AsynqServer) HandleCallbackTask(ctx context.Context, t *asynq.Task) error {
	// 解析任务载荷
	var payload CallbackTaskPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal task payload: %w", err)
	}

	logx.Infof("Processing callback task: %s", payload.TaskID)

	// 获取任务信息
	task, err := s.taskRepo.GetByID(ctx, payload.TaskID)
	if err != nil {
		return fmt.Errorf("failed to get task: %w", err)
	}

	// 更新任务状态为运行中
	if err := s.taskRepo.UpdateStatus(ctx, task.ID, model.TaskStatusRunning); err != nil {
		logx.Errorf("Failed to update task status to running: %v", err)
	}

	// 执行回调
	result := s.executeCallback(ctx, task, &payload)

	// 记录执行日志
	if err := s.recordExecutionLog(ctx, task, &payload, result); err != nil {
		logx.Errorf("Failed to record execution log: %v", err)
	}

	// 根据执行结果决定下一步
	if result.Success {
		// 回调成功，标记任务完成
		if err := s.taskRepo.UpdateStatus(ctx, task.ID, model.TaskStatusCompleted); err != nil {
			logx.Errorf("Failed to update task status to completed: %v", err)
		}
		logx.Infof("Task completed successfully: %s", task.ID)
		return nil
	}

	// 回调失败，检查是否需要重试
	if result.ShouldRetry && payload.RetryCount < payload.MaxRetries {
		// 更新重试次数
		task.CurrentRetry++
		if err := s.taskRepo.Update(ctx, task); err != nil {
			logx.Errorf("Failed to update task retry count: %v", err)
		}

		// 返回错误以触发重试
		return fmt.Errorf("callback failed, will retry: %s", result.ErrorMessage)
	}

	// 不再重试，标记任务失败
	if err := s.taskRepo.UpdateStatus(ctx, task.ID, model.TaskStatusFailed); err != nil {
		logx.Errorf("Failed to update task status to failed: %v", err)
	}

	logx.Infof("Task failed after all retries: %s", task.ID)
	return nil // 不返回错误，避免Asynq继续重试
}

// CallbackResult 回调执行结果
type CallbackResult struct {
	Success      bool
	ShouldRetry  bool
	StatusCode   int
	ResponseBody string
	ErrorMessage string
	Duration     time.Duration
}

// executeCallback 执行HTTP回调
func (s *AsynqServer) executeCallback(ctx context.Context, task *model.Task, payload *CallbackTaskPayload) *CallbackResult {
	logx.Infof("Executing callback to: %s", payload.CallbackURL)

	// 使用回调执行器执行HTTP请求
	result := s.executor.Execute(ctx, task)

	// 转换执行结果
	return &CallbackResult{
		Success:      result.Success,
		ShouldRetry:  result.ShouldRetry,
		StatusCode:   result.StatusCode,
		ResponseBody: result.ResponseBody,
		ErrorMessage: result.ErrorMessage,
		Duration:     result.Duration,
	}
}

// recordExecutionLog 记录执行日志
func (s *AsynqServer) recordExecutionLog(ctx context.Context, task *model.Task, payload *CallbackTaskPayload, result *CallbackResult) error {
	log := &model.ExecutionLog{
		ID:             generateID(),
		TaskID:         task.ID,
		ExecuteTime:    time.Now(),
		AttemptNumber:  payload.RetryCount + 1,
		RequestURL:     payload.CallbackURL,
		RequestMethod:  payload.HTTPMethod,
		RequestHeaders: payload.Headers,
		RequestBody:    string(payload.Payload),
		ResponseCode:   result.StatusCode,
		ResponseBody:   result.ResponseBody,
		Duration:       result.Duration.Milliseconds(),
		IsSuccess:      result.Success,
		ShouldRetry:    result.ShouldRetry,
		ErrorMessage:   result.ErrorMessage,
	}

	// 设置错误类型
	if !result.Success {
		if result.StatusCode == 0 {
			log.ErrorType = model.ErrorTypeConnectionError
		} else if result.StatusCode >= 500 {
			log.ErrorType = model.ErrorTypeHTTPError
		} else if result.StatusCode >= 400 {
			log.ErrorType = model.ErrorTypeHTTPError
		} else {
			log.ErrorType = model.ErrorTypeUnknown
		}
	}

	return s.logRepo.Create(ctx, log)
}

// generateID 生成唯一ID
func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// asynqLogger Asynq日志适配器
type asynqLogger struct{}

func (l *asynqLogger) Debug(args ...interface{}) {
	logx.Debug(args...)
}

func (l *asynqLogger) Info(args ...interface{}) {
	logx.Info(args...)
}

func (l *asynqLogger) Warn(args ...interface{}) {
	logx.Error(args...) // go-zero没有Warn级别，使用Error
}

func (l *asynqLogger) Error(args ...interface{}) {
	logx.Error(args...)
}

func (l *asynqLogger) Fatal(args ...interface{}) {
	logx.Error(args...)
}

func (l *asynqLogger) Debugf(format string, args ...interface{}) {
	logx.Debugf(format, args...)
}

func (l *asynqLogger) Infof(format string, args ...interface{}) {
	logx.Infof(format, args...)
}

func (l *asynqLogger) Warnf(format string, args ...interface{}) {
	logx.Errorf(format, args...) // go-zero没有Warn级别，使用Error
}

func (l *asynqLogger) Errorf(format string, args ...interface{}) {
	logx.Errorf(format, args...)
}

func (l *asynqLogger) Fatalf(format string, args ...interface{}) {
	logx.Errorf(format, args...)
}
