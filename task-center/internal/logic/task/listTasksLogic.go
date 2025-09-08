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

type ListTasksLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 查询任务列表，支持分页和过滤
func NewListTasksLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListTasksLogic {
	return &ListTasksLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListTasksLogic) ListTasks(req *types.ListTasksRequest) (resp *types.ListTasksResponse, err error) {
	// 转换筛选条件
	var status *model.TaskStatus
	if req.Status != "" {
		taskStatus := model.TaskStatus(req.Status)
		if !taskStatus.IsValid() {
			return nil, fmt.Errorf("invalid status: %s", req.Status)
		}
		status = &taskStatus
	}

	// 转换时间筛选
	var startTime, endTime *time.Time
	if req.StartTime != "" {
		if parsedTime, parseErr := time.Parse(time.RFC3339, req.StartTime); parseErr == nil {
			startTime = &parsedTime
		} else {
			return nil, fmt.Errorf("invalid start_time: %s", req.StartTime)
		}
	}
	if req.EndTime != "" {
		if parsedTime, parseErr := time.Parse(time.RFC3339, req.EndTime); parseErr == nil {
			endTime = &parsedTime
		} else {
			return nil, fmt.Errorf("invalid end_time: %s", req.EndTime)
		}
	}

	// 创建查询请求
	listReq := &service.ListTasksRequest{
		Status:    status,
		StartTime: startTime,
		EndTime:   endTime,
		Page:      int(req.Page),
		Size:      int(req.Size),
	}

	// 调用服务查询任务列表
	result, err := l.svcCtx.TaskService.ListTasks(l.ctx, listReq)
	if err != nil {
		return nil, fmt.Errorf("failed to list tasks: %w", err)
	}

	// 转换为响应类型
	resp = &types.ListTasksResponse{
		Tasks:      make([]types.TaskResponse, 0, len(result.Tasks)),
		Total:      result.Total,
		Page:       int64(result.Page),
		Size:       int64(result.Size),
		TotalPages: (result.Total + int64(result.Size) - 1) / int64(result.Size),
	}

	// 转换任务列表
	for _, task := range result.Tasks {
		taskResp := types.TaskResponse{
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
			taskResp.RetryIntervals = append(taskResp.RetryIntervals, interval.String())
		}

		// 添加可选字段
		if task.ExecuteAt != nil {
			taskResp.ExecuteAt = task.ExecuteAt.Format("2006-01-02T15:04:05Z07:00")
		}
		if task.NextExecuteAt != nil {
			taskResp.NextExecuteAt = task.NextExecuteAt.Format("2006-01-02T15:04:05Z07:00")
		}

		resp.Tasks = append(resp.Tasks, taskResp)
	}

	return resp, nil
}
