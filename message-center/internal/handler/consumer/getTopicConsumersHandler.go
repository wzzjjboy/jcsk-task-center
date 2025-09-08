package consumer

import (
	"errors"
	"net/http"

	"message-center/internal/logic/consumer"
	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/go-chi/chi/v5"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 获取Topic的消费者列表
func GetTopicConsumersHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PageRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		// 获取URL参数中的topic_id
		topicId := chi.URLParam(r, "topic_id")
		if topicId == "" {
			httpx.ErrorCtx(r.Context(), w, errors.New("topic id is required"))
			return
		}

		l := consumer.NewGetTopicConsumersLogic(r.Context(), svcCtx)
		resp, err := l.GetTopicConsumers(topicId, &req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
