// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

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
	// todo: add your logic here and delete this line

	return
}
