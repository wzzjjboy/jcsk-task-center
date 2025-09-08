package consumer

import (
	"errors"
	"net/http"

	"message-center/internal/logic/consumer"
	"message-center/internal/svc"

	"github.com/go-chi/chi/v5"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 注销消费者
func UnregisterConsumerHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 获取URL参数中的ID
		id := chi.URLParam(r, "id")
		if id == "" {
			httpx.ErrorCtx(r.Context(), w, errors.New("consumer id is required"))
			return
		}

		l := consumer.NewUnregisterConsumerLogic(r.Context(), svcCtx)
		resp, err := l.UnregisterConsumer(id)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
