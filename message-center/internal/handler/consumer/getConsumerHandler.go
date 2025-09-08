package consumer

import (
	"net/http"

	"message-center/internal/logic/consumer"
	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// 获取消费者详情
func GetConsumerHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetConsumerRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := consumer.NewGetConsumerLogic(r.Context(), svcCtx)
		resp, err := l.GetConsumer(req.Id)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
