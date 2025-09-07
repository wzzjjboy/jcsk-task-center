package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ CleanupConfigsModel = (*customCleanupConfigsModel)(nil)

type (
	// CleanupConfigsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customCleanupConfigsModel.
	CleanupConfigsModel interface {
		cleanupConfigsModel
	}

	customCleanupConfigsModel struct {
		*defaultCleanupConfigsModel
	}
)

// NewCleanupConfigsModel returns a model for the database table.
func NewCleanupConfigsModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) CleanupConfigsModel {
	return &customCleanupConfigsModel{
		defaultCleanupConfigsModel: newCleanupConfigsModel(conn, c, opts...),
	}
}
