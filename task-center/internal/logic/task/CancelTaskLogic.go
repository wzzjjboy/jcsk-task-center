package task

import (
	"context"
	"fmt"

	"task-center/internal/svc"
	"task-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CancelTaskLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 取消指定的任务
func NewCancelTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CancelTaskLogic {
	return &CancelTaskLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CancelTaskLogic) CancelTask(taskID string) (resp *types.SuccessResponse, err error) {
	if taskID == "" {
		return nil, fmt.Errorf("task ID is required")
	}

	// 调用任务服务取消任务
	err = l.svcCtx.TaskService.CancelTask(l.ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("failed to cancel task: %w", err)
	}

	return &types.SuccessResponse{
		Message: "Task cancelled successfully",
		Data:    taskID,
	}, nil
}
