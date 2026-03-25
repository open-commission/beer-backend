package sqlite

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ AlertRecordModel = (*customAlertRecordModel)(nil)

type (
	// AlertRecordModel is an interface to be customized, add more methods here,
	// and implement the added methods in customAlertRecordModel.
	AlertRecordModel interface {
		alertRecordModel
		withSession(session sqlx.Session) AlertRecordModel
	}

	customAlertRecordModel struct {
		*defaultAlertRecordModel
	}
)

// NewAlertRecordModel returns a model for the database table.
func NewAlertRecordModel(conn sqlx.SqlConn) AlertRecordModel {
	return &customAlertRecordModel{
		defaultAlertRecordModel: newAlertRecordModel(conn),
	}
}

func (m *customAlertRecordModel) withSession(session sqlx.Session) AlertRecordModel {
	return NewAlertRecordModel(sqlx.NewSqlConnFromSession(session))
}
