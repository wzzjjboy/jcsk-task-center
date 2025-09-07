package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ DelayTasksModel = (*customDelayTasksModel)(nil)

type (
	// DelayTasksModel is an interface to be customized, add more methods here,
	// and implement the added methods in customDelayTasksModel.
	DelayTasksModel interface {
		delayTasksModel
	}

	customDelayTasksModel struct {
		*defaultDelayTasksModel
	}
)

// NewDelayTasksModel returns a model for the database table.
func NewDelayTasksModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) DelayTasksModel {
	return &customDelayTasksModel{
		defaultDelayTasksModel: newDelayTasksModel(conn, c, opts...),
	}
}
