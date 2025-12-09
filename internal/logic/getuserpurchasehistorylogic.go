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
	// 从上下文中获取用户ID（在实际项目中应该从JWT token中解析）
	// 这里简化处理，假设用户ID为1
	userId := int64(1)

	// 查询用户的购买记录
	records, err := l.svcCtx.PurchaseRecordModel.FindByUserId(l.ctx, userId)
	if err != nil {
		return nil, err
	}

	// 转换为响应格式
	history := make([]types.PurchaseRecord, len(records))
	for i, record := range records {
		history[i] = types.PurchaseRecord{
			RecordId:     record.RecordId,
			UserId:       record.UserId,
			BeerType:     record.BeerType,
			Quantity:     int(record.Quantity),
			Amount:       record.Amount,
			PurchaseTime: record.PurchaseTime,
		}
	}

	resp = &types.PurchaseHistoryResponse{
		Code:    0,
		Message: "success",
		Data:    history,
	}

	return resp, nil
}
