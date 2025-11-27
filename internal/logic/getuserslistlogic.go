// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"beer/internal/svc"
	"beer/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUsersListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUsersListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUsersListLogic {
	return &GetUsersListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUsersListLogic) GetUsersList() (resp *types.UsersListResponse, err error) {
	// todo: add your logic here and delete this line

	return
}
