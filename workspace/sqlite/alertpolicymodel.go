package sqlite

import (
	"context"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ AlertPolicyModel = (*customAlertPolicyModel)(nil)

type (
	// AlertPolicyModel is an interface to be customized, add more methods here,
	// and implement the added methods in customAlertPolicyModel.
	AlertPolicyModel interface {
		alertPolicyModel
		withSession(session sqlx.Session) AlertPolicyModel
		FindAll(ctx context.Context) ([]*AlertPolicy, error)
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

// FindAll 获取所有报警策略
func (m *customAlertPolicyModel) FindAll(ctx context.Context) ([]*AlertPolicy, error) {
	query := "SELECT policy_id, name, condition, threshold, action, created_at, updated_at FROM alert_policy ORDER BY policy_id"
	var policies []*AlertPolicy
	err := m.conn.QueryRowsCtx(ctx, &policies, query)
	return policies, err
}
