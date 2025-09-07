package consumer

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"message-center/internal/logic/consumer"
	"message-center/internal/svc"
)

// 获取消费者详情
func GetConsumerHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := consumer.NewGetConsumerLogic(r.Context(), svcCtx)
		resp, err := l.GetConsumer()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
