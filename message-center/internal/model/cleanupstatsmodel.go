package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ CleanupStatsModel = (*customCleanupStatsModel)(nil)

type (
	// CleanupStatsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customCleanupStatsModel.
	CleanupStatsModel interface {
		cleanupStatsModel
	}

	customCleanupStatsModel struct {
		*defaultCleanupStatsModel
	}
)

// NewCleanupStatsModel returns a model for the database table.
func NewCleanupStatsModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) CleanupStatsModel {
	return &customCleanupStatsModel{
		defaultCleanupStatsModel: newCleanupStatsModel(conn, c, opts...),
	}
}
