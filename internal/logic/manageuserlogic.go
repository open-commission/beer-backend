// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"beer/internal/svc"
	"beer/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ManageUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewManageUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ManageUserLogic {
	return &ManageUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ManageUserLogic) ManageUser(req *types.ManageUserRequest) (resp *types.BaseResponse, err error) {
	// todo: add your logic here and delete this line

	return
}
