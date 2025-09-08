package consumer

import (
	"context"
	"fmt"

	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateConsumerLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新消费者
func NewUpdateConsumerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateConsumerLogic {
	return &UpdateConsumerLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateConsumerLogic) UpdateConsumer(id string, req *types.UpdateConsumerRequest) (resp *types.ConsumerResponse, err error) {
	l.Infof("UpdateConsumer called with id: %s, request: %+v", id, req)

	// 调用 TopicService 更新消费者
	if l.svcCtx.TopicService == nil {
		l.Error("TopicService is not initialized")
		return nil, fmt.Errorf("topic service is not available")
	}

	resp, err = l.svcCtx.TopicService.UpdateConsumer(l.ctx, id, req)
	if err != nil {
		l.Errorf("update consumer failed: %v", err)
		return nil, err
	}

	l.Infof("consumer updated successfully: %s", resp.Id)
	return resp, nil
}
