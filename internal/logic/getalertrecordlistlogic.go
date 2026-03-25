// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"database/sql"

	"beer/internal/svc"
	"beer/internal/types"
	"beer/workspace/sqlite"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetAlertRecordListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetAlertRecordListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAlertRecordListLogic {
	return &GetAlertRecordListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetAlertRecordListLogic) GetAlertRecordList() (resp *types.AlertRecordListResponse, err error) {
	query := `
		SELECT ar.alert_id, ar.policy_id, ar.device_id, ar.condition, ar.current_value, 
		       ar.threshold, ar.status, ar.triggered_at, ar.handled_at, ar.handler, 
		       ar.action, ar.remark, ap.name as policy_name
		FROM alert_record ar
		LEFT JOIN alert_policy ap ON ar.policy_id = ap.policy_id
		ORDER BY ar.triggered_at DESC
	`

	var records []struct {
		sqlite.AlertRecord
		PolicyName sql.NullString
	}

	err = l.svcCtx.Conn.QueryRowsCtx(l.ctx, &records, query)
	if err != nil {
		return nil, err
	}

	recordList := make([]types.AlertRecordInfo, 0, len(records))
	for _, r := range records {
		policyName := ""
		if r.PolicyName.Valid {
			policyName = r.PolicyName.String
		}

		handledAt := int64(0)
		if r.HandledAt.Valid {
			handledAt = r.HandledAt.Int64
		}

		handler := ""
		if r.Handler.Valid {
			handler = r.Handler.String
		}

		action := ""
		if r.Action.Valid {
			action = r.Action.String
		}

		remark := ""
		if r.Remark.Valid {
			remark = r.Remark.String
		}

		recordList = append(recordList, types.AlertRecordInfo{
			AlertId:      r.AlertId,
			PolicyId:     r.PolicyId,
			PolicyName:   policyName,
			DeviceId:     r.DeviceId,
			Condition:    r.Condition,
			CurrentValue: r.CurrentValue,
			Threshold:    r.Threshold,
			Status:       r.Status,
			TriggeredAt:  r.TriggeredAt,
			HandledAt:    handledAt,
			Handler:      handler,
			Action:       action,
			Remark:       remark,
		})
	}

	return &types.AlertRecordListResponse{
		Code:    0,
		Message: "获取成功",
		Data:    recordList,
	}, nil
}
