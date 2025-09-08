package consumer

import (
	"context"
	"fmt"

	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UnregisterConsumerLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 注销消费者
func NewUnregisterConsumerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UnregisterConsumerLogic {
	return &UnregisterConsumerLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UnregisterConsumerLogic) UnregisterConsumer(id string) (resp *types.CommonResponse, err error) {
	l.Infof("UnregisterConsumer called with id: %s", id)

	// 调用 TopicService 注销消费者
	if l.svcCtx.TopicService == nil {
		l.Error("TopicService is not initialized")
		return nil, fmt.Errorf("topic service is not available")
	}

	err = l.svcCtx.TopicService.UnregisterConsumer(l.ctx, id)
	if err != nil {
		l.Errorf("unregister consumer failed: %v", err)
		return nil, err
	}

	l.Infof("consumer unregistered successfully: %s", id)
	return &types.CommonResponse{
		Code:    0,
		Message: "Consumer unregistered successfully",
	}, nil
}
