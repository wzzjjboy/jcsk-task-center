package consumer

import (
	"context"
	"fmt"

	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListConsumersLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取消费者列表
func NewListConsumersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListConsumersLogic {
	return &ListConsumersLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListConsumersLogic) ListConsumers(req *types.PageRequest) (resp *types.ListConsumersResponse, err error) {
	l.Infof("ListConsumers called with request: %+v", req)

	// 调用 TopicService 获取消费者列表
	if l.svcCtx.TopicService == nil {
		l.Error("TopicService is not initialized")
		return nil, fmt.Errorf("topic service is not available")
	}

	resp, err = l.svcCtx.TopicService.ListConsumers(l.ctx, req)
	if err != nil {
		l.Errorf("list consumers failed: %v", err)
		return nil, err
	}

	l.Infof("consumers listed successfully, count: %d", len(resp.Items))
	return resp, nil
}
