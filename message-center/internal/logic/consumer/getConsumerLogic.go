package consumer

import (
	"context"
	"fmt"

	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetConsumerLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取消费者详情
func NewGetConsumerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetConsumerLogic {
	return &GetConsumerLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetConsumerLogic) GetConsumer(id string) (resp *types.ConsumerResponse, err error) {
	l.Infof("GetConsumer called with id: %s", id)

	// 调用 TopicService 获取消费者详情
	if l.svcCtx.TopicService == nil {
		l.Error("TopicService is not initialized")
		return nil, fmt.Errorf("topic service is not available")
	}

	resp, err = l.svcCtx.TopicService.GetConsumer(l.ctx, id)
	if err != nil {
		l.Errorf("get consumer failed: %v", err)
		return nil, err
	}

	l.Infof("consumer retrieved successfully: %s", resp.Id)
	return resp, nil
}
