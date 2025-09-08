package consumer

import (
	"context"
	"fmt"

	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RegisterConsumerLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 注册消费者
func NewRegisterConsumerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterConsumerLogic {
	return &RegisterConsumerLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RegisterConsumerLogic) RegisterConsumer(req *types.RegisterConsumerRequest) (resp *types.ConsumerResponse, err error) {
	l.Infof("RegisterConsumer called with request: %+v", req)

	// 调用 TopicService 注册消费者
	if l.svcCtx.TopicService == nil {
		l.Error("TopicService is not initialized")
		return nil, fmt.Errorf("topic service is not available")
	}

	resp, err = l.svcCtx.TopicService.RegisterConsumer(l.ctx, req)
	if err != nil {
		l.Errorf("register consumer failed: %v", err)
		return nil, err
	}

	l.Infof("consumer registered successfully: %s", resp.Id)
	return resp, nil
}
