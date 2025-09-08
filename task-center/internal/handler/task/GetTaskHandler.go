package task

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
	"task-center/internal/logic/task"
	"task-center/internal/svc"
)

// 根据任务ID查询任务详情
func GetTaskHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := pathvar.Vars(r)
		taskID := vars["id"]

		l := task.NewGetTaskLogic(r.Context(), svcCtx)
		resp, err := l.GetTask(taskID)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
