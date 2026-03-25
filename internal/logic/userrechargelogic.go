// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"database/sql"
	"time"

	"beer/internal/svc"
	"beer/internal/types"
	"beer/workspace/sqlite"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type UserRechargeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserRechargeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserRechargeLogic {
	return &UserRechargeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UserRechargeLogic) UserRecharge(req *types.RechargeRequest) (resp *types.RechargeResponse, err error) {
	// 查询用户余额
	balanceRecord, err := l.svcCtx.UserBalanceModel.FindOne(l.ctx, req.UserId)
	if err != nil {
		if err == sqlx.ErrNotFound {
			// 用户余额不存在，创建默认余额
			balanceRecord = &sqlite.UserBalance{
				UserId:  req.UserId,
				Balance: 0.0,
			}
			_, err = l.svcCtx.UserBalanceModel.Insert(l.ctx, balanceRecord)
			if err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}

	// 更新余额
	balanceRecord.Balance += req.Amount
	balanceRecord.UpdatedAt = sql.NullInt64{Int64: time.Now().Unix(), Valid: true}
	err = l.svcCtx.UserBalanceModel.Update(l.ctx, balanceRecord)
	if err != nil {
		return nil, err
	}

	return &types.RechargeResponse{
		Code:    0,
		Message: "充值成功",
		Data: types.BalanceData{
			UserId:  req.UserId,
			Balance: balanceRecord.Balance,
		},
	}, nil
}
