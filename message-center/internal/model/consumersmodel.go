package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ ConsumersModel = (*customConsumersModel)(nil)

type (
	// ConsumersModel is an interface to be customized, add more methods here,
	// and implement the added methods in customConsumersModel.
	ConsumersModel interface {
		consumersModel
	}

	customConsumersModel struct {
		*defaultConsumersModel
	}
)

// NewConsumersModel returns a model for the database table.
func NewConsumersModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) ConsumersModel {
	return &customConsumersModel{
		defaultConsumersModel: newConsumersModel(conn, c, opts...),
	}
}
