package task

import (
	"fmt"
	"time"

	"task-center/internal/model"
	"task-center/internal/types"
)

// convertTaskToResponse 将model.Task转换为types.TaskResponse
func convertTaskToResponse(task *model.Task) *types.TaskResponse {
	if task == nil {
		return nil
	}

	// 转换重试间隔
	retryIntervals := make([]string, len(task.RetryIntervals))
	for i, interval := range task.RetryIntervals {
		retryIntervals[i] = interval.String()
	}

	resp := &types.TaskResponse{
		Id:             task.ID,
		AsynqTaskId:    task.AsynqTaskID,
		CallbackUrl:    task.CallbackURL,
		Payload:        string(task.Payload),
		RetryIntervals: retryIntervals,
		MaxRetries:     int64(task.MaxRetries),
		CurrentRetry:   int64(task.CurrentRetry),
		Status:         string(task.Status),
		Timeout:        fmt.Sprintf("%dms", task.Timeout),
		Description:    task.Description,
		CreatedAt:      task.CreatedAt.Format(time.RFC3339),
		UpdatedAt:      task.UpdatedAt.Format(time.RFC3339),
	}

	// 可选字段
	if task.ExecuteAt != nil {
		resp.ExecuteAt = task.ExecuteAt.Format(time.RFC3339)
	}
	if task.NextExecuteAt != nil {
		resp.NextExecuteAt = task.NextExecuteAt.Format(time.RFC3339)
	}

	return resp
}

// convertTasksToResponse 将model.Task切片转换为types.TaskResponse切片
func convertTasksToResponse(tasks []*model.Task) []types.TaskResponse {
	if len(tasks) == 0 {
		return []types.TaskResponse{}
	}

	responses := make([]types.TaskResponse, len(tasks))
	for i, task := range tasks {
		if resp := convertTaskToResponse(task); resp != nil {
			responses[i] = *resp
		}
	}

	return responses
}
