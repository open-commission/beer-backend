// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"database/sql"
	"time"

	"beer/internal/svc"
	"beer/internal/types"
	"beer/workspace/mysql"

	"github.com/zeromicro/go-zero/core/logx"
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
	// 从上下文中获取用户ID（在实际项目中应该从JWT token中解析）
	// 这里简化处理，假设用户ID为1
	userId := int64(1)

	// 定义啤酒价格
	beerPrices := map[string]float64{
		"ipa":     12.0,
		"stout":   10.0,
		"pilsner": 8.0,
		"lager":   9.0,
		"ale":     11.0,
		"wheat":   6.0,
	}

	// 检查啤酒类型是否有效
	price, ok := beerPrices[req.BeerType]
	if !ok {
		return nil, sql.ErrNoRows
	}

	// 计算总金额
	amount := price * float64(req.Quantity)

	// 创建购买记录
	record := &mysql.PurchaseRecord{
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

	// 构造响应
	resp = &types.PurchaseResponse{
		Code:    0,
		Message: "购买成功",
		Data: types.PurchaseResult{
			RecordId:     record.RecordId,
			UserId:       userId,
			BeerType:     req.BeerType,
			Quantity:     req.Quantity,
			Amount:       amount,
			Balance:      0.0, // 简化处理，实际应该查询用户余额
			PurchaseTime: record.PurchaseTime,
		},
	}

	return resp, nil
}
