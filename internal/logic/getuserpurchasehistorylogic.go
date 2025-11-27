// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"beer/internal/svc"
	"beer/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserPurchaseHistoryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserPurchaseHistoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserPurchaseHistoryLogic {
	return &GetUserPurchaseHistoryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUserPurchaseHistoryLogic) GetUserPurchaseHistory() (resp *types.PurchaseHistoryResponse, err error) {
	// todo: add your logic here and delete this line

	return
}
