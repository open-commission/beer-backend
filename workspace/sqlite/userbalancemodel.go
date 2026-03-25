package sqlite

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ UserBalanceModel = (*customUserBalanceModel)(nil)

type (
	// UserBalanceModel is an interface to be customized, add more methods here,
	// and implement the added methods in customUserBalanceModel.
	UserBalanceModel interface {
		userBalanceModel
		withSession(session sqlx.Session) UserBalanceModel
	}

	customUserBalanceModel struct {
		*defaultUserBalanceModel
	}
)

// NewUserBalanceModel returns a model for the database table.
func NewUserBalanceModel(conn sqlx.SqlConn) UserBalanceModel {
	return &customUserBalanceModel{
		defaultUserBalanceModel: newUserBalanceModel(conn),
	}
}

func (m *customUserBalanceModel) withSession(session sqlx.Session) UserBalanceModel {
	return NewUserBalanceModel(sqlx.NewSqlConnFromSession(session))
}
