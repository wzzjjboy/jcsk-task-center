package svc

import (
	"log"
	"time"

	"task-center/internal/alert"
	"task-center/internal/asynq"
	"task-center/internal/cleanup"
	"task-center/internal/config"
	"task-center/internal/database"
	"task-center/internal/metrics"
	"task-center/internal/repository"
	"task-center/internal/scheduler"
	"task-center/internal/service"

	"github.com/zeromicro/go-zero/core/logx"
)

type ServiceContext struct {
	Config              config.Config
	MySQL               *database.MySQLConnection
	Redis               *database.RedisConnection
	TaskRepo            repository.TaskRepository
	LogRepo             repository.ExecutionLogRepository
	MetricRepo          repository.MetricRepository
	AsynqMgr            asynq.AsynqTaskManager
	AsynqServer         *asynq.AsynqServer
	TaskService         service.TaskService
	RetryScheduler      scheduler.RetryScheduler
	TaskScheduler       *scheduler.TaskScheduler
	BackgroundService   scheduler.BackgroundService
	CleanupService      cleanup.DataCleanupService
	PrometheusCollector *metrics.PrometheusMetricsCollector
	MetricsCalculator   *metrics.MetricsCalculator
	RealTimeUpdater     *metrics.RealTimeMetricsUpdater
	EventPublisher      metrics.EventPublisher
	AlertService        *alert.AlertService
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 初始化MySQL连接
	mysql, err := database.NewMySQLConnection(c.Database)
	if err != nil {
		logx.Errorf("Failed to initialize MySQL connection: %v", err)
		log.Fatalf("Failed to initialize MySQL connection: %v", err)
	}

	// 初始化Redis连接
	redis, err := database.NewRedisConnection(c.Redis)
	if err != nil {
		logx.Errorf("Failed to initialize Redis connection: %v", err)
		log.Fatalf("Failed to initialize Redis connection: %v", err)
	}

	// 初始化仓储层
	taskRepo := repository.NewTaskRepository(mysql.GetDB())
	logRepo := repository.NewExecutionLogRepository(mysql.GetDB())
	metricRepo := repository.NewMetricRepository(mysql.GetDB())

	// 初始化Asynq任务管理器
	asynqMgr, err := asynq.NewAsynqTaskManager(redis.GetClient(), c.Asynq)
	if err != nil {
		logx.Errorf("Failed to initialize Asynq task manager: %v", err)
		log.Fatalf("Failed to initialize Asynq task manager: %v", err)
	}

	// 初始化Asynq服务器
	asynqServer := asynq.NewAsynqServer(redis.GetClient(), c.Asynq, taskRepo, logRepo)

	// 初始化任务服务
	taskService := service.NewTaskService(taskRepo, logRepo, asynqMgr)

	// 初始化调度器组件
	retryScheduler := scheduler.NewRetryScheduler(taskRepo, logRepo, asynqMgr)
	statusManager := scheduler.NewTaskStatusManager(taskRepo)
	backgroundService := scheduler.NewBackgroundService(retryScheduler, c)
	taskScheduler := scheduler.NewTaskScheduler(retryScheduler, backgroundService, statusManager)

	// 初始化数据清理服务
	cleanupService := cleanup.NewDataCleanupService(c.Cleanup, taskRepo, logRepo, metricRepo)

	// 初始化监控组件
	prometheusCollector := metrics.NewPrometheusMetricsCollector()
	metricsCalculator := metrics.NewMetricsCalculator(taskRepo, logRepo, metricRepo, time.Hour)
	realTimeUpdater := metrics.NewRealTimeMetricsUpdater(prometheusCollector, 100, 5*time.Second)
	eventPublisher := metrics.NewDefaultEventPublisher(realTimeUpdater)

	// 初始化告警服务
	alertConfig := convertAlertConfig(&c.Alert)
	alertService, err := alert.NewAlertService(alertConfig)
	if err != nil {
		logx.Errorf("Failed to initialize alert service: %v", err)
		log.Fatalf("Failed to initialize alert service: %v", err)
	}

	logx.Info("Service context initialized successfully")

	return &ServiceContext{
		Config:              c,
		MySQL:               mysql,
		Redis:               redis,
		TaskRepo:            taskRepo,
		LogRepo:             logRepo,
		MetricRepo:          metricRepo,
		AsynqMgr:            asynqMgr,
		AsynqServer:         asynqServer,
		TaskService:         taskService,
		RetryScheduler:      retryScheduler,
		TaskScheduler:       taskScheduler,
		BackgroundService:   backgroundService,
		CleanupService:      cleanupService,
		PrometheusCollector: prometheusCollector,
		MetricsCalculator:   metricsCalculator,
		RealTimeUpdater:     realTimeUpdater,
		EventPublisher:      eventPublisher,
		AlertService:        alertService,
	}
}

// Close 关闭所有连接
func (ctx *ServiceContext) Close() {
	// 停止告警服务
	if ctx.AlertService != nil {
		if err := ctx.AlertService.Stop(); err != nil {
			logx.Errorf("Failed to stop alert service: %v", err)
		}
	}

	// 停止实时指标更新器
	if ctx.RealTimeUpdater != nil {
		if err := ctx.RealTimeUpdater.Stop(); err != nil {
			logx.Errorf("Failed to stop real-time metrics updater: %v", err)
		}
	}

	// 停止数据清理服务
	if ctx.CleanupService != nil {
		if err := ctx.CleanupService.Stop(); err != nil {
			logx.Errorf("Failed to stop cleanup service: %v", err)
		}
	}

	// 停止后台服务
	if ctx.BackgroundService != nil {
		if err := ctx.BackgroundService.Stop(); err != nil {
			logx.Errorf("Failed to stop background service: %v", err)
		}
	}

	// 停止Asynq服务器
	if ctx.AsynqServer != nil {
		ctx.AsynqServer.Stop()
	}

	// 关闭Asynq任务管理器
	if ctx.AsynqMgr != nil {
		if err := ctx.AsynqMgr.Close(); err != nil {
			logx.Errorf("Failed to close Asynq task manager: %v", err)
		}
	}

	// 关闭MySQL连接
	if ctx.MySQL != nil {
		if err := ctx.MySQL.Close(); err != nil {
			logx.Errorf("Failed to close MySQL connection: %v", err)
		}
	}

	// 关闭Redis连接
	if ctx.Redis != nil {
		if err := ctx.Redis.Close(); err != nil {
			logx.Errorf("Failed to close Redis connection: %v", err)
		}
	}

	logx.Info("Service context closed")
}

// convertAlertConfig 转换告警配置
func convertAlertConfig(config *config.AlertConfig) *alert.AlertConfig {
	if config == nil {
		return &alert.AlertConfig{Enabled: false}
	}

	alertConfig := &alert.AlertConfig{
		Enabled: config.Enabled,
	}

	// 转换邮件配置
	if config.Email != nil {
		alertConfig.Email = &alert.EmailConfig{
			SMTPHost:  config.Email.SMTPHost,
			SMTPPort:  config.Email.SMTPPort,
			Username:  config.Email.Username,
			Password:  config.Email.Password,
			From:      config.Email.From,
			To:        config.Email.To,
			Subject:   config.Email.Subject,
			EnableTLS: config.Email.EnableTLS,
			Timeout:   config.Email.Timeout,
		}
	}

	// 转换钉钉配置
	if config.DingTalk != nil {
		alertConfig.DingTalk = &alert.DingTalkConfig{
			WebhookURL: config.DingTalk.WebhookURL,
			Secret:     config.DingTalk.Secret,
			AtMobiles:  config.DingTalk.AtMobiles,
			AtUserIds:  config.DingTalk.AtUserIds,
			IsAtAll:    config.DingTalk.IsAtAll,
			Timeout:    config.DingTalk.Timeout,
		}
	}

	// 转换告警规则
	if config.Rules != nil {
		alertConfig.Rules = make([]*alert.AlertRule, len(config.Rules))
		for i, rule := range config.Rules {
			alertConfig.Rules[i] = &alert.AlertRule{
				Name:     rule.Name,
				Type:     alert.AlertType(rule.Type),
				Level:    alert.AlertLevel(rule.Level),
				Enabled:  rule.Enabled,
				Handlers: rule.Handlers,
			}

			if rule.Condition != nil {
				alertConfig.Rules[i].Condition = &alert.AlertCondition{
					Metric:    rule.Condition.Metric,
					Operator:  rule.Condition.Operator,
					Threshold: rule.Condition.Threshold,
					Duration:  rule.Condition.Duration,
				}
			}

			if rule.Throttle != nil {
				alertConfig.Rules[i].Throttle = &alert.ThrottleConfig{
					Interval: rule.Throttle.Interval,
					MaxCount: rule.Throttle.MaxCount,
				}
			}
		}
	}

	return alertConfig
}
