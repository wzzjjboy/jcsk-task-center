package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ MessageLogsModel = (*customMessageLogsModel)(nil)

type (
	// MessageLogsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customMessageLogsModel.
	MessageLogsModel interface {
		messageLogsModel
	}

	customMessageLogsModel struct {
		*defaultMessageLogsModel
	}
)

// NewMessageLogsModel returns a model for the database table.
func NewMessageLogsModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) MessageLogsModel {
	return &customMessageLogsModel{
		defaultMessageLogsModel: newMessageLogsModel(conn, c, opts...),
	}
}
