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
	// 默认管理员用户 ID 固定为 1
	userId := int64(1)

	// 查询用户余额，如果不存在则创建默认余额
	balanceRecord, err := l.svcCtx.UserBalanceModel.FindOne(l.ctx, userId)
	if err != nil {
		if err == sqlx.ErrNotFound {
			// 用户余额不存在，创建默认余额 0
			defaultBalance := &sqlite.UserBalance{
				UserId:    userId,
				Balance:   0.0,
				UpdatedAt: sql.NullInt64{Int64: time.Now().Unix(), Valid: true},
			}
			_, err = l.svcCtx.UserBalanceModel.Insert(l.ctx, defaultBalance)
			if err != nil {
				return nil, err
			}
			balanceRecord = defaultBalance
		} else {
			return nil, err
		}
	}

	resp = &types.UserBalanceResponse{
		Code:    0,
		Message: "success",
		Data: types.BalanceData{
			UserId:  userId,
			Balance: balanceRecord.Balance,
		},
	}

	return resp, nil
}
