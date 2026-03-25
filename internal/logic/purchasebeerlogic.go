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

type PurchaseBeerLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPurchaseBeerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PurchaseBeerLogic {
	return &PurchaseBeerLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PurchaseBeerLogic) PurchaseBeer(req *types.PurchaseRequest) (resp *types.PurchaseResponse, err error) {
	// 默认管理员用户 ID 固定为 1
	userId := int64(1)

	// 如果请求中没有传入金额，则使用默认价格计算
	amount := req.Amount
	if amount <= 0 {
		// 定义啤酒价格（单位：元/500 毫升）
		beerPrices := map[string]float64{
			"青岛啤酒":     8.0,
			"燕京啤酒":     7.0,
			"百威啤酒":     10.0,
			"嘉士伯啤酒":   9.0,
			"科罗娜啤酒":   12.0,
			"喜力啤酒":     11.0,
			"健力士黑啤":   15.0,
			"福佳白啤":     13.0,
		}

		// 检查啤酒类型是否有效
		price, ok := beerPrices[req.BeerType]
		if !ok {
			return nil, sql.ErrNoRows
		}

		// 计算总金额
		amount = price * float64(req.Quantity)
	}

	// 创建购买记录
	record := &sqlite.PurchaseRecord{
		UserId:       userId,
		BeerType:     req.BeerType,
		Quantity:     int64(req.Quantity),
		Amount:       amount,
		PurchaseTime: time.Now().Unix(),
	}

	// 插入购买记录到数据库
	_, err = l.svcCtx.PurchaseRecordModel.Insert(l.ctx, record)
	if err != nil {
		return nil, err
	}

	// 查询用户余额，如果不存在则创建默认余额
	balanceRecord, err := l.svcCtx.UserBalanceModel.FindOne(l.ctx, userId)
	if err != nil {
		if err == sqlx.ErrNotFound {
			// 用户余额不存在，创建默认余额 0
			defaultBalance := &sqlite.UserBalance{
				UserId:  userId,
				Balance: 0.0,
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

	// 构造响应
	resp = &types.PurchaseResponse{
		Code:    0,
		Message: "购买成功",
		Data: types.PurchaseResult{
			RecordId:     record.RecordId,
			UserId:       userId,
			BeerType:     req.BeerType,
			Quantity:     req.Quantity,
			Volume:       req.Volume,
			Amount:       amount,
			Balance:      balanceRecord.Balance,
			PurchaseTime: record.PurchaseTime,
		},
	}

	return resp, nil
}
