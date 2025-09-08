package topic

import (
	"context"
	"fmt"

	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateTopicLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 创建Topic
func NewCreateTopicLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateTopicLogic {
	return &CreateTopicLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateTopicLogic) CreateTopic(req *types.CreateTopicRequest) (resp *types.TopicResponse, err error) {
	l.Logger.Infof("CreateTopic called with request: %+v", req)

	// 调用 TopicService 创建 Topic
	if l.svcCtx.TopicService == nil {
		l.Logger.Error("TopicService is not initialized")
		return nil, fmt.Errorf("topic service is not available")
	}

	resp, err = l.svcCtx.TopicService.CreateTopic(l.ctx, req)
	if err != nil {
		l.Logger.Errorf("create topic failed: %v", err)
		return nil, err
	}

	l.Logger.Infof("topic created successfully: %s", resp.Id)
	return resp, nil
}
