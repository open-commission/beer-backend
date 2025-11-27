// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"beer/internal/svc"
	"beer/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ManageUserBalanceLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewManageUserBalanceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ManageUserBalanceLogic {
	return &ManageUserBalanceLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ManageUserBalanceLogic) ManageUserBalance(req *types.ManageUserBalanceRequest) (resp *types.BaseResponse, err error) {
	// todo: add your logic here and delete this line

	return
}
