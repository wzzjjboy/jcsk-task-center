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

// 更新消费者
func UpdateConsumerHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UpdateConsumerRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		// 获取URL参数中的ID
		id := chi.URLParam(r, "id")
		if id == "" {
			httpx.ErrorCtx(r.Context(), w, errors.New("consumer id is required"))
			return
		}

		l := consumer.NewUpdateConsumerLogic(r.Context(), svcCtx)
		resp, err := l.UpdateConsumer(id, &req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
