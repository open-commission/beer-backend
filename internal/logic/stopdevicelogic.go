// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"beer/internal/svc"
	"beer/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type StopDeviceLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewStopDeviceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *StopDeviceLogic {
	return &StopDeviceLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *StopDeviceLogic) StopDevice(req *types.DeviceControlRequest) (resp *types.BaseResponse, err error) {
	// 模拟停止设备操作
	// 在实际项目中，这里会调用硬件接口或者发送指令给设备

	resp = &types.BaseResponse{
		Code:    0,
		Message: "设备停止成功",
	}

	return resp, nil
}
