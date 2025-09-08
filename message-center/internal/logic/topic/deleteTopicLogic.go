package topic

import (
	"context"
	"fmt"

	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteTopicLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除Topic
func NewDeleteTopicLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteTopicLogic {
	return &DeleteTopicLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteTopicLogic) DeleteTopic(id string) (resp *types.CommonResponse, err error) {
	l.Logger.Infof("DeleteTopic called with id: %s", id)

	// 参数验证
	if id == "" {
		l.Logger.Error("topic id is required")
		return &types.CommonResponse{
			Code:    400,
			Message: "Topic ID is required",
		}, fmt.Errorf("topic id is required")
	}

	// 临时mock实现 - 等待ServiceContext修复后替换
	l.Logger.Infof("Mock: deleting topic with id: %s", id)

	// 模拟删除成功
	l.Logger.Infof("Mock: topic deleted successfully for id: %s", id)

	return &types.CommonResponse{
		Code:    200,
		Message: "Topic deleted successfully",
	}, nil
}
