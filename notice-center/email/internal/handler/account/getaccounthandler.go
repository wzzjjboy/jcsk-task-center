package account

import (
	"net/http"

	"email-service/internal/logic/account"
	"email-service/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 获取账号详情
func GetAccountHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := account.NewGetAccountLogic(r.Context(), svcCtx)
		resp, err := l.GetAccount()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
