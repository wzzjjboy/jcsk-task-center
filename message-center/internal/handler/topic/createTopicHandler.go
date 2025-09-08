package topic

import (
	"net/http"
	"time"

	"message-center/internal/logger"
	"message-center/internal/logic/topic"
	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// 创建Topic
func CreateTopicHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		startTime := time.Now()
		enhancedLogger := logger.APIEnhancedLogger.WithContext(r.Context())

		enhancedLogger.Info(r.Context(), "CreateTopic request started", "method", r.Method, "path", r.URL.Path)

		var req types.CreateTopicRequest
		if err := httpx.Parse(r, &req); err != nil {
			enhancedLogger.Error(r.Context(), "Parse request failed", err)
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := topic.NewCreateTopicLogic(r.Context(), svcCtx)
		resp, err := l.CreateTopic(&req)

		// 记录API调用日志
		duration := time.Since(startTime)
		statusCode := http.StatusOK
		if err != nil {
			statusCode = http.StatusInternalServerError
		}

		enhancedLogger.LogAPICall(r.Context(), r.Method, r.URL.Path, statusCode, duration, "")

		if err != nil {
			enhancedLogger.Error(r.Context(), "CreateTopic failed", err, "topic_name", req.Name)
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			enhancedLogger.Info(r.Context(), "CreateTopic completed successfully", "topic_name", req.Name, "topic_id", resp.Id)
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
