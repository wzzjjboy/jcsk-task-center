package consumer

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"message-center/internal/logic/consumer"
	"message-center/internal/svc"
	"message-center/internal/types"
)

// 更新消费者
func UpdateConsumerHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UpdateConsumerRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := consumer.NewUpdateConsumerLogic(r.Context(), svcCtx)
		resp, err := l.UpdateConsumer(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
