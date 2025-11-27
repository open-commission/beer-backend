// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"beer/internal/svc"
	"beer/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SetAlertPolicyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSetAlertPolicyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetAlertPolicyLogic {
	return &SetAlertPolicyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SetAlertPolicyLogic) SetAlertPolicy(req *types.AlertPolicyRequest) (resp *types.BaseResponse, err error) {
	// todo: add your logic here and delete this line

	return
}
