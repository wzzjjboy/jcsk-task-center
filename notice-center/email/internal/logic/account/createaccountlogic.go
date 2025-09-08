package account

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"email-service/internal/svc"
	"email-service/internal/types"
	"email-service/shared/errors"
	"email-service/shared/model"
	"email-service/shared/smtp"
	"email-service/shared/utils"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateAccountLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 创建账号
func NewCreateAccountLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateAccountLogic {
	return &CreateAccountLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateAccountLogic) CreateAccount(req *types.CreateAccountRequest) (resp *types.CreateAccountResponse, err error) {
	// 验证请求参数
	if err := l.validateCreateAccountRequest(req); err != nil {
		return nil, err
	}

	// 生成账号ID
	accountId := utils.GenerateID("account")

	// 序列化配置
	configJson := "{}"
	if req.Config != nil && len(req.Config) > 0 {
		if configBytes, err := json.Marshal(req.Config); err == nil {
			configJson = string(configBytes)
		}
	}

	// 创建账号记录
	account := &model.EmailAccounts{
		Id:         accountId,
		Name:       req.Name,
		Platform:   req.Platform,
		Host:       req.Host,
		Port:       int64(req.Port),
		Username:   req.Username,
		Password:   req.Password, // 实际应用中应该加密存储
		EnableSsl:  req.EnableSSL,
		Weight:     int64(req.Weight),
		MaxPerHour: int64(req.MaxPerHour),
		Status:     "active",
		Config:     sql.NullString{String: configJson, Valid: true},
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	// 测试连接
	sender := smtp.NewSMTPSender(30 * time.Second)
	if err := sender.TestConnection(account); err != nil {
		l.Logger.Errorf("Failed to test connection for account %s: %v", req.Name, err)
		return nil, errors.ErrAccountTestFailed
	}

	// 保存到数据库
	_, err = l.svcCtx.EmailAccountsModel.Insert(l.ctx, account)
	if err != nil {
		l.Logger.Errorf("Failed to insert email account: %v", err)
		return nil, errors.ErrAccountCreateFailed
	}

	// TODO: 创建账号统计记录（需要先生成AccountStats模型）

	l.Logger.Infof("Email account created successfully: %s", accountId)

	return &types.CreateAccountResponse{
		Id:      accountId,
		Message: "Account created successfully",
	}, nil
}

// validateCreateAccountRequest 验证创建账号请求
func (l *CreateAccountLogic) validateCreateAccountRequest(req *types.CreateAccountRequest) error {
	if req.Name == "" {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "account name is required")
	}

	if req.Platform == "" {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "platform is required")
	}

	if req.Host == "" {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "SMTP host is required")
	}

	if req.Port <= 0 || req.Port > 65535 {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "invalid SMTP port")
	}

	if req.Username == "" {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "username is required")
	}

	if !utils.ValidateEmail(req.Username) {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "invalid email address in username")
	}

	if req.Password == "" {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "password is required")
	}

	if req.Weight < 1 || req.Weight > 100 {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "weight must be between 1 and 100")
	}

	if req.MaxPerHour < 1 {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "max per hour must be greater than 0")
	}

	return nil
}
