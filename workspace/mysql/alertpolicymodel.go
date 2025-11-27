package mysql

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ AlertPolicyModel = (*customAlertPolicyModel)(nil)

type (
	// AlertPolicyModel is an interface to be customized, add more methods here,
	// and implement the added methods in customAlertPolicyModel.
	AlertPolicyModel interface {
		alertPolicyModel
		withSession(session sqlx.Session) AlertPolicyModel
	}

	customAlertPolicyModel struct {
		*defaultAlertPolicyModel
	}
)

// NewAlertPolicyModel returns a model for the database table.
func NewAlertPolicyModel(conn sqlx.SqlConn) AlertPolicyModel {
	return &customAlertPolicyModel{
		defaultAlertPolicyModel: newAlertPolicyModel(conn),
	}
}

func (m *customAlertPolicyModel) withSession(session sqlx.Session) AlertPolicyModel {
	return NewAlertPolicyModel(sqlx.NewSqlConnFromSession(session))
}
