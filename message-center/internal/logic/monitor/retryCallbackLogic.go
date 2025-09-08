package monitor

import (
	"context"
	"fmt"

	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RetryCallbackLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 重试回调接口
func NewRetryCallbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RetryCallbackLogic {
	return &RetryCallbackLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RetryCallbackLogic) RetryCallback(req *types.RetryCallbackRequest) (resp *types.CommonResponse, err error) {
	l.Logger.Infof("RetryCallback called with request: %+v", req)

	// 参数验证
	if req.MessageId == "" {
		l.Logger.Error("message_id is required")
		return &types.CommonResponse{
			Code:    400,
			Message: "message_id is required",
		}, nil
	}

	if req.ConsumerId == "" {
		l.Logger.Error("consumer_id is required")
		return &types.CommonResponse{
			Code:    400,
			Message: "consumer_id is required",
		}, nil
	}

	// 调用重试回调服务处理重试
	if l.svcCtx.RetryCallbackService == nil {
		l.Logger.Error("RetryCallbackService is not initialized")
		return &types.CommonResponse{
			Code:    500,
			Message: "retry callback service is not available",
		}, nil
	}

	err = l.svcCtx.RetryCallbackService.HandleRetryCallback(l.ctx, req)
	if err != nil {
		l.Logger.Errorf("handle retry callback failed: %v", err)
		return &types.CommonResponse{
			Code:    500,
			Message: fmt.Sprintf("handle retry callback failed: %v", err),
		}, nil
	}

	l.Logger.Infof("retry callback handled successfully: message_id=%s, consumer_id=%s",
		req.MessageId, req.ConsumerId)

	return &types.CommonResponse{
		Code:    200,
		Message: "retry callback handled successfully",
	}, nil
}
