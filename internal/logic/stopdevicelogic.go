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
	// todo: add your logic here and delete this line

	return
}
