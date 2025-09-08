package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ EmailAccountsModel = (*customEmailAccountsModel)(nil)

type (
	// EmailAccountsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customEmailAccountsModel.
	EmailAccountsModel interface {
		emailAccountsModel
		withSession(session sqlx.Session) EmailAccountsModel
	}

	customEmailAccountsModel struct {
		*defaultEmailAccountsModel
	}
)

// NewEmailAccountsModel returns a model for the database table.
func NewEmailAccountsModel(conn sqlx.SqlConn) EmailAccountsModel {
	return &customEmailAccountsModel{
		defaultEmailAccountsModel: newEmailAccountsModel(conn),
	}
}

func (m *customEmailAccountsModel) withSession(session sqlx.Session) EmailAccountsModel {
	return NewEmailAccountsModel(sqlx.NewSqlConnFromSession(session))
}
