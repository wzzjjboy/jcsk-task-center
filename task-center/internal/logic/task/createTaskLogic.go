package task

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"task-center/internal/model"
	"task-center/internal/service"
	"task-center/internal/svc"
	"task-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateTaskLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 创建新的回调任务
func NewCreateTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateTaskLogic {
	return &CreateTaskLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateTaskLogic) CreateTask(req *types.CreateTaskRequest) (resp *types.TaskResponse, err error) {
	l.Infof("CreateTask: callback_url=%s", req.CallbackUrl)
	l.Infof("CreateTask step 1: starting request processing")

	// 转换重试间隔
	var retryIntervals model.DurationSlice
	for _, intervalStr := range req.RetryIntervals {
		if duration, parseErr := time.ParseDuration(intervalStr); parseErr == nil {
			retryIntervals = append(retryIntervals, duration)
		} else {
			l.Errorf("Invalid retry interval: %s, error: %v", intervalStr, parseErr)
			return nil, fmt.Errorf("invalid retry interval: %s", intervalStr)
		}
	}
	l.Infof("CreateTask step 2: retry intervals parsed: %v", retryIntervals)

	// 转换超时时间
	timeout := int64(30000) // 默认 30 秒
	if req.Timeout != "" {
		if duration, parseErr := time.ParseDuration(req.Timeout); parseErr == nil {
			timeout = duration.Milliseconds()
		} else {
			l.Errorf("Invalid timeout: %s, error: %v", req.Timeout, parseErr)
			return nil, fmt.Errorf("invalid timeout: %s", req.Timeout)
		}
	}
	l.Infof("CreateTask step 3: timeout parsed: %d ms", timeout)

	// 转换执行时间
	var executeAt *time.Time
	if req.ExecuteAt != "" {
		if parsedTime, parseErr := time.Parse(time.RFC3339, req.ExecuteAt); parseErr == nil {
			executeAt = &parsedTime
		} else {
			return nil, fmt.Errorf("invalid execute_at time: %s", req.ExecuteAt)
		}
	}

	// 创建任务请求
	createReq := &service.CreateTaskRequest{
		CallbackURL:    req.CallbackUrl,
		HTTPMethod:     "POST", // 默认使用POST方法
		Payload:        []byte(req.Payload),
		RetryIntervals: req.RetryIntervals,
		Timeout:        int(timeout),
		ExecuteAt:      executeAt,
		Description:    req.Description,
		MaxRetries:     len(retryIntervals), // 根据重试间隔设置最大重试次数
		Priority:       5,                   // 默认优先级
	}

	// 调用服务创建任务
	l.Infof("Calling TaskService.CreateTask with request: %+v", createReq)
	task, err := l.svcCtx.TaskService.CreateTask(l.ctx, createReq)
	if err != nil {
		l.Errorf("TaskService.CreateTask failed: %v", err)
		return nil, fmt.Errorf("failed to create task: %w", err)
	}
	l.Infof("TaskService.CreateTask success: task_id=%s", task.ID)

	// 转换为响应类型
	resp = &types.TaskResponse{
		Id:           task.ID,
		AsynqTaskId:  task.AsynqTaskID,
		CallbackUrl:  task.CallbackURL,
		Payload:      string(task.Payload.RawMessage),
		MaxRetries:   int64(task.MaxRetries),
		CurrentRetry: int64(task.CurrentRetry),
		Status:       string(task.Status),
		Timeout:      strconv.FormatInt(task.Timeout, 10) + "ms",
		Description:  task.Description,
		CreatedAt:    task.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:    task.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	// 转换重试间隔
	for _, interval := range task.RetryIntervals {
		resp.RetryIntervals = append(resp.RetryIntervals, interval.String())
	}

	// 添加可选字段
	if task.ExecuteAt != nil {
		resp.ExecuteAt = task.ExecuteAt.Format("2006-01-02T15:04:05Z07:00")
	}
	if task.NextExecuteAt != nil {
		resp.NextExecuteAt = task.NextExecuteAt.Format("2006-01-02T15:04:05Z07:00")
	}

	return resp, nil
}
