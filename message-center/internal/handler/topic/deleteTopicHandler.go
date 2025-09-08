package topic

import (
	"net/http"

	"message-center/internal/logic/topic"
	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// 删除Topic
func DeleteTopicHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.DeleteTopicRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := topic.NewDeleteTopicLogic(r.Context(), svcCtx)
		resp, err := l.DeleteTopic(req.Id)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
