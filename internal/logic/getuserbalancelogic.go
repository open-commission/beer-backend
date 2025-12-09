// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"beer/internal/svc"
	"beer/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserBalanceLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserBalanceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserBalanceLogic {
	return &GetUserBalanceLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUserBalanceLogic) GetUserBalance() (resp *types.UserBalanceResponse, err error) {
	// 从上下文中获取用户ID（在实际项目中应该从JWT token中解析）
	// 这里简化处理，假设用户ID为1
	
	// 简化处理，假设所有用户的余额都是1000.0
	balance := 1000.0
	
	resp = &types.UserBalanceResponse{
		Code:    0,
		Message: "success",
		Data: types.BalanceData{
			UserId:  1,
			Balance: balance,
		},
	}
	
	return resp, nil
}