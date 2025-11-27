package mysql

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ PurchaseRecordModel = (*customPurchaseRecordModel)(nil)

type (
	// PurchaseRecordModel is an interface to be customized, add more methods here,
	// and implement the added methods in customPurchaseRecordModel.
	PurchaseRecordModel interface {
		purchaseRecordModel
		withSession(session sqlx.Session) PurchaseRecordModel
	}

	customPurchaseRecordModel struct {
		*defaultPurchaseRecordModel
	}
)

// NewPurchaseRecordModel returns a model for the database table.
func NewPurchaseRecordModel(conn sqlx.SqlConn) PurchaseRecordModel {
	return &customPurchaseRecordModel{
		defaultPurchaseRecordModel: newPurchaseRecordModel(conn),
	}
}

func (m *customPurchaseRecordModel) withSession(session sqlx.Session) PurchaseRecordModel {
	return NewPurchaseRecordModel(sqlx.NewSqlConnFromSession(session))
}
