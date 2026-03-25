// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"beer/internal/svc"
	"beer/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetAlertPolicyListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetAlertPolicyListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAlertPolicyListLogic {
	return &GetAlertPolicyListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetAlertPolicyListLogic) GetAlertPolicyList() (resp *types.AlertPolicyListResponse, err error) {
	policies, err := l.svcCtx.AlertPolicyModel.FindAll(l.ctx)
	if err != nil {
		logx.Errorf("查询报警策略失败：%v", err)
		return nil, err
	}

	policyList := make([]types.AlertPolicyInfo, 0, len(policies))
	for _, p := range policies {
		createdAt := int64(0)
		if p.CreatedAt.Valid {
			createdAt = p.CreatedAt.Int64
		}
		policyList = append(policyList, types.AlertPolicyInfo{
			PolicyId:  p.PolicyId,
			Name:      p.Name,
			Condition: p.Condition,
			Threshold: p.Threshold,
			Action:    p.Action,
			CreatedAt: createdAt,
		})
	}

	return &types.AlertPolicyListResponse{
		Code:    0,
		Message: "获取成功",
		Data:    policyList,
	}, nil
}
