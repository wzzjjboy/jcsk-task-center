package task

import (
	"context"
	"fmt"
	"strconv"

	"task-center/internal/svc"
	"task-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTaskLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 根据任务ID查询任务详情
func NewGetTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTaskLogic {
	return &GetTaskLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetTaskLogic) GetTask(taskID string) (resp *types.TaskResponse, err error) {
	if taskID == "" {
		return nil, fmt.Errorf("task ID is required")
	}

	// 调用任务服务获取任务详情
	task, err := l.svcCtx.TaskService.GetTask(l.ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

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
