package consumer

import (
	"context"
	"fmt"

	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTopicConsumersLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取Topic的消费者列表
func NewGetTopicConsumersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTopicConsumersLogic {
	return &GetTopicConsumersLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetTopicConsumersLogic) GetTopicConsumers(topicId string, req *types.PageRequest) (resp *types.ListConsumersResponse, err error) {
	l.Infof("GetTopicConsumers called with topicId: %s, request: %+v", topicId, req)

	// 调用 TopicService 获取Topic的消费者列表
	if l.svcCtx.TopicService == nil {
		l.Error("TopicService is not initialized")
		return nil, fmt.Errorf("topic service is not available")
	}

	resp, err = l.svcCtx.TopicService.GetTopicConsumers(l.ctx, topicId, req)
	if err != nil {
		l.Errorf("get topic consumers failed: %v", err)
		return nil, err
	}

	l.Infof("topic consumers retrieved successfully, count: %d", len(resp.Items))
	return resp, nil
}
