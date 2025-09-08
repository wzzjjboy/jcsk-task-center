package topic

import (
	"context"
	"fmt"

	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateTopicLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新Topic
func NewUpdateTopicLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateTopicLogic {
	return &UpdateTopicLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateTopicLogic) UpdateTopic(req *types.UpdateTopicRequest) (resp *types.TopicResponse, err error) {
	l.Logger.Infof("UpdateTopic called with request: %+v", req)

	// 调用 TopicService 更新 Topic
	if l.svcCtx.TopicService == nil {
		l.Logger.Error("TopicService is not initialized")
		return nil, fmt.Errorf("topic service is not available")
	}

	resp, err = l.svcCtx.TopicService.UpdateTopic(l.ctx, req.Id, req)
	if err != nil {
		l.Logger.Errorf("update topic failed: %v", err)
		return nil, err
	}

	l.Logger.Infof("topic updated successfully: %s", resp.Id)
	return resp, nil
}
