package topic

import (
	"context"

	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListTopicsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取Topic列表
func NewListTopicsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListTopicsLogic {
	return &ListTopicsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListTopicsLogic) ListTopics(req *types.PageRequest) (resp *types.ListTopicsResponse, err error) {
	l.Logger.Infof("ListTopics called with request: %+v", req)

	// 参数验证和默认值设置
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}
	if req.PageSize > 100 {
		req.PageSize = 100 // 限制最大页面大小
	}

	// 临时mock实现 - 返回示例数据
	l.Logger.Infof("Mock: returning sample topic list")

	return &types.ListTopicsResponse{
		PageResponse: types.PageResponse{
			Total:    2,
			Page:     req.Page,
			PageSize: req.PageSize,
			Pages:    1,
		},
		Items: []types.TopicResponse{
			{
				Id:             "topic-1",
				Name:           "sample-topic-1",
				QueueDriver:    "redis",
				MaxRetryCount:  3,
				RetryIntervals: []int{1, 5, 10},
				Description:    "Sample topic 1",
				Status:         "active",
				CreatedAt:      "2025-09-08T13:20:00Z",
				UpdatedAt:      "2025-09-08T13:20:00Z",
			},
			{
				Id:             "topic-2",
				Name:           "sample-topic-2",
				QueueDriver:    "rabbitmq",
				MaxRetryCount:  5,
				RetryIntervals: []int{1, 3, 5, 10, 30},
				Description:    "Sample topic 2",
				Status:         "active",
				CreatedAt:      "2025-09-08T13:15:00Z",
				UpdatedAt:      "2025-09-08T13:15:00Z",
			},
		},
	}, nil
}
