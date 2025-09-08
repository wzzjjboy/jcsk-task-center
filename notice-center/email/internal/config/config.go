package config

import (
	"email-service/shared/config"

	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	Database      config.DatabaseConfig
	Redis         config.RedisConfig
	Email         config.EmailConfig
	DelayTask     config.DelayTaskConfig
	MessageCenter config.MessageCenterConfig
}
