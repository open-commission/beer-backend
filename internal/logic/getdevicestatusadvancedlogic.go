// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"beer/internal/svc"
	"beer/internal/types"
	"beer/workspace/sqlite"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetDeviceStatusAdvancedLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetDeviceStatusAdvancedLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetDeviceStatusAdvancedLogic {
	return &GetDeviceStatusAdvancedLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetDeviceStatusAdvancedLogic) GetDeviceStatusAdvanced() (resp *types.DeviceStatusAdvancedResponse, err error) {
	// 获取第一个设备的状态
	devices, err := l.getAllDevices()
	if err != nil {
		return nil, err
	}

	var device *sqlite.DeviceStatus
	if len(devices) > 0 {
		device = &devices[0]
	} else {
		// 如果没有设备，返回默认值
		return &types.DeviceStatusAdvancedResponse{
			Code:    0,
			Message: "未找到设备",
			Data: types.DeviceStatusAdvanced{
				DeviceId:    "device-001",
				Status:      "stopped",
				Temperature: 25.0,
				WaterLevel:  "normal",
				FlowSpeed:   0.0,
				LastUpdated: 0,
			},
		}, nil
	}

	// 判断水位状态
	waterLevel := "normal"
	if device.Humidity.Valid {
		// 湿度 < 20% 认为是危险水位
		if device.Humidity.Float64 < 20 {
			waterLevel = "danger"
		}
	}

	flowSpeed := 0.0
	if device.Humidity.Valid {
		flowSpeed = device.Humidity.Float64
	}

	temperature := 25.0
	if device.Temperature.Valid {
		temperature = device.Temperature.Float64
	}

	return &types.DeviceStatusAdvancedResponse{
		Code:    0,
		Message: "获取成功",
		Data: types.DeviceStatusAdvanced{
			DeviceId:    device.DeviceId,
			Status:      device.Status,
			Temperature: temperature,
			WaterLevel:  waterLevel,
			FlowSpeed:   flowSpeed,
			LastUpdated: device.LastUpdated.Int64,
		},
	}, nil
}

// getAllDevices 获取所有设备
func (l *GetDeviceStatusAdvancedLogic) getAllDevices() ([]sqlite.DeviceStatus, error) {
	query := "SELECT device_id, status, temperature, humidity, last_updated FROM device_status"
	var devices []sqlite.DeviceStatus

	err := l.svcCtx.Conn.QueryRowsCtx(l.ctx, &devices, query)
	if err != nil {
		return nil, err
	}

	return devices, nil
}
