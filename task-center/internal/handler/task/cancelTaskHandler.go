package task

import (
	"net/http"

	"task-center/internal/logic/task"
	"task-center/internal/svc"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

// 取消指定的任务
func CancelTaskHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 获取路径参数
		vars := pathvar.Vars(r)
		taskID := vars["id"]

		l := task.NewCancelTaskLogic(r.Context(), svcCtx, taskID)
		resp, err := l.CancelTask()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
