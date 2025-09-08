package message

import (
	"context"

	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PublishMessageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 发布消息
func NewPublishMessageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishMessageLogic {
	return &PublishMessageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PublishMessageLogic) PublishMessage(req *types.PublishMessageRequest) (resp *types.PublishMessageResponse, err error) {
	l.Infof("PublishMessage called with request: %+v", req)

	// 调用 ProducerService 发布消息
	if l.svcCtx.ProducerService == nil {
		l.Error("ProducerService is not initialized")
		return &types.PublishMessageResponse{
			Status:  "failed",
			Message: "producer service is not available",
		}, nil
	}

	resp, err = l.svcCtx.ProducerService.PublishMessage(l.ctx, req)
	if err != nil {
		l.Errorf("publish message failed: %v", err)
		return &types.PublishMessageResponse{
			Status:  "failed",
			Message: err.Error(),
		}, nil
	}

	l.Infof("message published successfully: %s", resp.MessageId)
	return resp, nil
}
