package task

import (
	"strconv"
	"time"

	"task-center/internal/model"
	"task-center/internal/types"
)

// convertTaskToResponse 转换任务模型为响应格式
func convertTaskToResponse(task *model.Task) *types.TaskResponse {
	resp := &types.TaskResponse{
		Id:           task.ID,
		AsynqTaskId:  task.AsynqTaskID,
		CallbackUrl:  task.CallbackURL,
		Payload:      string(task.Payload),
		MaxRetries:   int64(task.MaxRetries),
		CurrentRetry: int64(task.CurrentRetry),
		Status:       string(task.Status),
		Timeout:      strconv.Itoa(int(task.Timeout)) + "ms",
		Description:  task.Description,
		CreatedAt:    task.CreatedAt.Format(time.RFC3339),
		UpdatedAt:    task.UpdatedAt.Format(time.RFC3339),
	}

	// 转换重试间隔
	if len(task.RetryIntervals) > 0 {
		intervals := make([]string, len(task.RetryIntervals))
		for i, interval := range task.RetryIntervals {
			intervals[i] = interval.String()
		}
		resp.RetryIntervals = intervals
	}

	// 转换执行时间
	if task.ExecuteAt != nil {
		resp.ExecuteAt = task.ExecuteAt.Format(time.RFC3339)
	}

	if task.NextExecuteAt != nil {
		resp.NextExecuteAt = task.NextExecuteAt.Format(time.RFC3339)
	}

	return resp
}

// convertTasksToResponse 转换任务列表为响应格式
func convertTasksToResponse(tasks []*model.Task) []types.TaskResponse {
	responses := make([]types.TaskResponse, len(tasks))
	for i, task := range tasks {
		responses[i] = *convertTaskToResponse(task)
	}
	return responses
}
