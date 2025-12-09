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
	// 模拟获取用户列表
	// 在实际项目中，这里会从数据库查询用户列表信息
	
	users := []types.UserInfoSimple{
		{
			UserId:   1,
			Username: "user1",
			Email:    "user1@example.com",
			Balance:  100.0,
		},
		{
			UserId:   2,
			Username: "user2",
			Email:    "user2@example.com",
			Balance:  200.0,
		},
		{
			UserId:   3,
			Username: "user3",
			Email:    "user3@example.com",
			Balance:  300.0,
		},
	}
	
	resp = &types.UsersListResponse{
		Code:    0,
		Message: "success",
		Data:    users,
	}
	
	return resp, nil
}