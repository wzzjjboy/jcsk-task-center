package topic

import (
	"net/http"

	"message-center/internal/logic/topic"
	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// 更新Topic
func UpdateTopicHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UpdateTopicRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := topic.NewUpdateTopicLogic(r.Context(), svcCtx)
		resp, err := l.UpdateTopic(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
