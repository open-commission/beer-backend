// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"math/rand"
	"time"

	"beer/internal/svc"
	"beer/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetDeviceStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetDeviceStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetDeviceStatusLogic {
	return &GetDeviceStatusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetDeviceStatusLogic) GetDeviceStatus() (resp *types.DeviceStatusResponse, err error) {
	// 模拟设备状态数据
	statuses := []string{"running", "stopped", "error"}
	
	resp = &types.DeviceStatusResponse{
		Code:    0,
		Message: "success",
		Data: types.DeviceStatus{
			DeviceId:    "device_001",
			Status:      statuses[rand.Intn(len(statuses))], // 随机选择一个状态
			Temperature: rand.Float64()*40 + 10,            // 温度范围 10-50°C
			Humidity:    rand.Float64()*50 + 30,            // 湿度范围 30-80%
			LastUpdated: time.Now().Unix(),
		},
	}
	
	return resp, nil
}