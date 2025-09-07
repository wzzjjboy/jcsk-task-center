package consumer

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"message-center/internal/logic/consumer"
	"message-center/internal/svc"
)

// 注销消费者
func UnregisterConsumerHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := consumer.NewUnregisterConsumerLogic(r.Context(), svcCtx)
		resp, err := l.UnregisterConsumer()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
