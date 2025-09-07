package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ MessageProcessStatusModel = (*customMessageProcessStatusModel)(nil)

type (
	// MessageProcessStatusModel is an interface to be customized, add more methods here,
	// and implement the added methods in customMessageProcessStatusModel.
	MessageProcessStatusModel interface {
		messageProcessStatusModel
	}

	customMessageProcessStatusModel struct {
		*defaultMessageProcessStatusModel
	}
)

// NewMessageProcessStatusModel returns a model for the database table.
func NewMessageProcessStatusModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) MessageProcessStatusModel {
	return &customMessageProcessStatusModel{
		defaultMessageProcessStatusModel: newMessageProcessStatusModel(conn, c, opts...),
	}
}
