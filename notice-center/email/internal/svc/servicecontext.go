package svc

import (
	"database/sql"

	"email-service/internal/config"
	"email-service/shared/database"
	"email-service/shared/email"
	"email-service/shared/messagecenter"
	"email-service/shared/model"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config              config.Config
	DB                  *sql.DB
	EmailTasksModel     model.EmailTasksModel
	EmailAccountsModel  model.EmailAccountsModel
	EmailProcessor      *email.EmailProcessor
	MessageCenterClient *messagecenter.MessageCenterClient
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 初始化数据库连接
	db := database.MustNewMysqlConnection(c.Database)

	// 创建sqlx连接
	sqlxConn := sqlx.NewSqlConnFromDB(db)

	// 初始化模型
	emailTasksModel := model.NewEmailTasksModel(sqlxConn)
	emailAccountsModel := model.NewEmailAccountsModel(sqlxConn)

	// 初始化邮件处理器
	emailProcessor := email.NewEmailProcessor()

	// 初始化消息中心客户端
	messageCenterClient := messagecenter.NewMessageCenterClient(c.MessageCenter)

	return &ServiceContext{
		Config:              c,
		DB:                  db,
		EmailTasksModel:     emailTasksModel,
		EmailAccountsModel:  emailAccountsModel,
		EmailProcessor:      emailProcessor,
		MessageCenterClient: messageCenterClient,
	}
}
