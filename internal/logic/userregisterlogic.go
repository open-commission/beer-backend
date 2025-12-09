// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"beer/workspace/mysql"
	"context"
	"crypto/md5"
	"database/sql"
	"fmt"

	"beer/internal/svc"
	"beer/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserRegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserRegisterLogic {
	return &UserRegisterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UserRegisterLogic) UserRegister(req *types.RegisterRequest) (resp *types.RegisterResponse, err error) {
	// 检查用户名是否已存在
	_, err = l.svcCtx.UserModel.FindOneByUsername(l.ctx, req.Username)
	if err == nil {
		// 用户名已存在
		return nil, fmt.Errorf("用户名已存在")
	}

	// 构造 User 对象
	user := &mysql.User{
		Username: req.Username,
		Password: fmt.Sprintf("%x", md5.Sum([]byte(req.Password))), // MD5加密密码
		Status:   "active",
	}

	// 设置可选字段
	if req.Email != "" {
		user.Email = sql.NullString{String: req.Email, Valid: true}
	}

	if req.Phone != "" {
		user.Phone = sql.NullString{String: req.Phone, Valid: true}
	}

	// 插入用户数据
	result, err := l.svcCtx.UserModel.Insert(l.ctx, user)
	if err != nil {
		return nil, err
	}

	// 获取插入的用户ID
	userId, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	resp = &types.RegisterResponse{
		Code:    0,
		Message: "注册成功",
		Data: types.RegisterData{
			UserId:   userId,
			Username: req.Username,
		},
	}
	return resp, nil
}
