package topic

import (
	"context"
	"fmt"

	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTopicLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取Topic详情
func NewGetTopicLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTopicLogic {
	return &GetTopicLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetTopicLogic) GetTopic(id string) (resp *types.TopicResponse, err error) {
	l.Logger.Infof("GetTopic called with id: %s", id)

	// 参数验证
	if id == "" {
		l.Logger.Error("topic id is required")
		return nil, fmt.Errorf("topic id is required")
	}

	// 临时mock实现 - 返回示例数据
	l.Logger.Infof("Mock: returning sample topic for id: %s", id)

	return &types.TopicResponse{
		Id:             id,
		Name:           "sample-topic-" + id,
		QueueDriver:    "redis",
		MaxRetryCount:  3,
		RetryIntervals: []int{1, 5, 10},
		Description:    "Sample topic for ID: " + id,
		Status:         "active",
		CreatedAt:      "2025-09-08T13:20:00Z",
		UpdatedAt:      "2025-09-08T13:20:00Z",
	}, nil
}
