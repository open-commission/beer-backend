// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"beer/internal/svc"
	"beer/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserInfoLogic {
	return &UserInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UserInfoLogic) UserInfo() (resp *types.UserInfoResponse, err error) {
	// 从上下文中获取用户ID（在实际项目中应该从JWT token中解析）
	// 这里简化处理，假设用户ID为1
	userId := int64(1)

	// 根据用户ID查找用户信息
	user, err := l.svcCtx.UserModel.FindOne(l.ctx, userId)
	if err != nil {
		return nil, err
	}

	resp = &types.UserInfoResponse{
		Code:    0,
		Message: "success",
		Data: types.UserInfo{
			UserId:    user.UserId,
			Username:  user.Username,
			Email:     user.Email.String,
			Phone:     user.Phone.String,
			CreatedAt: user.CreatedAt.Int64,
		},
	}
	return resp, nil
}
