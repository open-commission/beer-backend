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

type DeviceControlAdvancedLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeviceControlAdvancedLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeviceControlAdvancedLogic {
	return &DeviceControlAdvancedLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeviceControlAdvancedLogic) DeviceControlAdvanced(req *types.DeviceControlAdvancedRequest) (resp *types.BaseResponse, err error) {
	// 查询设备状态，如果不存在则创建
	device, err := l.svcCtx.DeviceStatusModel.FindOne(l.ctx, req.DeviceId)
	if err != nil {
		if err == sqlx.ErrNotFound {
			// 设备不存在，创建新设备
			now := time.Now().Unix()
			device = &sqlite.DeviceStatus{
				DeviceId:    req.DeviceId,
				Status:      "running",
				Temperature: sql.NullFloat64{Float64: 25.0, Valid: true},
				Humidity:    sql.NullFloat64{Float64: 2.5, Valid: true},
				LastUpdated: sql.NullInt64{Int64: now, Valid: true},
			}
			_, err = l.svcCtx.DeviceStatusModel.Insert(l.ctx, device)
			if err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}

	// 根据控制动作更新设备状态
	switch req.Action {
	case "heat":
		// 加热：提高温度
		device.Temperature = sql.NullFloat64{Float64: req.Value, Valid: true}
	case "cool":
		// 降温：降低温度
		device.Temperature = sql.NullFloat64{Float64: req.Value, Valid: true}
	case "flow_speed":
		// 流速控制：更新湿度字段存储流速（复用字段）
		device.Humidity = sql.NullFloat64{Float64: req.Value, Valid: true}
	default:
		return nil, sql.ErrNoRows
	}

	device.LastUpdated = sql.NullInt64{Int64: time.Now().Unix(), Valid: true}
	err = l.svcCtx.DeviceStatusModel.Update(l.ctx, device)
	if err != nil {
		return nil, err
	}

	return &types.BaseResponse{
		Code:    0,
		Message: "设备控制成功",
	}, nil
}
