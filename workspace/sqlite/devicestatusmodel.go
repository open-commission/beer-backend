package sqlite

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ DeviceStatusModel = (*customDeviceStatusModel)(nil)

type (
	// DeviceStatusModel is an interface to be customized, add more methods here,
	// and implement the added methods in customDeviceStatusModel.
	DeviceStatusModel interface {
		deviceStatusModel
		withSession(session sqlx.Session) DeviceStatusModel
	}

	customDeviceStatusModel struct {
		*defaultDeviceStatusModel
	}
)

// NewDeviceStatusModel returns a model for the database table.
func NewDeviceStatusModel(conn sqlx.SqlConn) DeviceStatusModel {
	return &customDeviceStatusModel{
		defaultDeviceStatusModel: newDeviceStatusModel(conn),
	}
}

func (m *customDeviceStatusModel) withSession(session sqlx.Session) DeviceStatusModel {
	return NewDeviceStatusModel(sqlx.NewSqlConnFromSession(session))
}
