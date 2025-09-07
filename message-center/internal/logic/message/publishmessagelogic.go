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
	// todo: add your logic here and delete this line

	return
}
