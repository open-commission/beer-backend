// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"beer/internal/svc"
	"beer/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ManagePurchaseInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewManagePurchaseInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ManagePurchaseInfoLogic {
	return &ManagePurchaseInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ManagePurchaseInfoLogic) ManagePurchaseInfo(req *types.ManagePurchaseRequest) (resp *types.BaseResponse, err error) {
	// todo: add your logic here and delete this line

	return
}
