package handler

import (
	"net/http"

	"task-center/internal/handler/system"
	"task-center/internal/handler/task"
	"task-center/internal/middleware"
	"task-center/internal/svc"

	"github.com/zeromicro/go-zero/rest"
)

// RegisterCustomHandlers 注册自定义路由和中间件
func RegisterCustomHandlers(server *rest.Server, serverCtx *svc.ServiceContext) {
	// 应用全局中间件
	server.Use(rest.ToMiddleware(middleware.ErrorHandlerMiddleware()))
	server.Use(rest.ToMiddleware(middleware.CreateValidationMiddleware()))

	// 系统监控API路由（不需要验证）
	server.AddRoutes(
		[]rest.Route{
			{
				Method:  http.MethodGet,
				Path:    "/health",
				Handler: system.HealthCheckHandler(serverCtx),
			},
			{
				Method:  http.MethodGet,
				Path:    "/metrics",
				Handler: system.MetricsHandler(serverCtx),
			},
			{
				Method:  http.MethodGet,
				Path:    "/prometheus",
				Handler: system.PrometheusHandler(serverCtx),
			},
		},
		rest.WithPrefix("/api/v1"),
	)

	// 任务相关API路由（需要参数验证）
	server.AddRoutes(
		[]rest.Route{
			{
				Method:  http.MethodPost,
				Path:    "/tasks",
				Handler: task.CreateTaskHandler(serverCtx),
			},
			{
				Method:  http.MethodGet,
				Path:    "/tasks",
				Handler: task.ListTasksHandler(serverCtx),
			},
			{
				Method:  http.MethodGet,
				Path:    "/tasks/:id",
				Handler: task.GetTaskHandler(serverCtx),
			},
			{
				Method:  http.MethodDelete,
				Path:    "/tasks/:id",
				Handler: task.CancelTaskHandler(serverCtx),
			},
		},
		rest.WithPrefix("/api/v1"),
	)
}

// SetupMiddlewares 设置中间件
func SetupMiddlewares(server *rest.Server) {
	// 错误处理中间件
	server.Use(rest.ToMiddleware(middleware.ErrorHandlerMiddleware()))

	// 请求验证中间件
	server.Use(rest.ToMiddleware(middleware.CreateValidationMiddleware()))

	// CORS中间件（如果需要）
	server.Use(rest.ToMiddleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Request-ID")

			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	}))
}
