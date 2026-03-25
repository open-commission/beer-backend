// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"beer/internal/svc"
	"beer/internal/types"
	"context"
	"database/sql"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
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
	// 默认管理员用户 ID 固定为 1
	userId := int64(1)

	// 先尝试通过 userId 查找
	user, err := l.svcCtx.UserModel.FindOne(l.ctx, userId)
	if err == sqlx.ErrNotFound {
		// userId 找不到，尝试通过 username 查找
		user, err = l.svcCtx.UserModel.FindOneByUsername(l.ctx, "admin")
	}

	if err != nil && err != sqlx.ErrNotFound {
		return nil, err
	}

	if user == nil {
		// 用户不存在，返回错误
		return nil, sql.ErrNoRows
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
