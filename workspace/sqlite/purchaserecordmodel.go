package sqlite

import (
	"context"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ PurchaseRecordModel = (*customPurchaseRecordModel)(nil)

type (
	// PurchaseRecordModel is an interface to be customized, add more methods here,
	// and implement the added methods in customPurchaseRecordModel.
	PurchaseRecordModel interface {
		purchaseRecordModel
		withSession(session sqlx.Session) PurchaseRecordModel
		FindByUserId(ctx context.Context, userId int64) ([]*PurchaseRecord, error)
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

// FindByUserId 根据用户 ID 查找购买记录
func (m *customPurchaseRecordModel) FindByUserId(ctx context.Context, userId int64) ([]*PurchaseRecord, error) {
	query := `select ` + purchaseRecordRows + ` from ` + m.table + ` where user_id = ? order by purchase_time desc`
	var resp []*PurchaseRecord
	err := m.conn.QueryRowsCtx(ctx, &resp, query, userId)
	return resp, err
}
