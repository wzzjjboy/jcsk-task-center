package email

import (
	"net/http"

	"email-service/internal/logic/email"
	"email-service/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 查询任务详情
func GetTaskDetailHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := email.NewGetTaskDetailLogic(r.Context(), svcCtx)
		resp, err := l.GetTaskDetail()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
