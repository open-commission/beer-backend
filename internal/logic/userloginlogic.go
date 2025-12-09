// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"crypto/md5"
	"fmt"
	"time"

	"beer/internal/svc"
	"beer/internal/types"

	"github.com/golang-jwt/jwt/v4"
	"github.com/zeromicro/go-zero/core/logx"
)

type UserLoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserLoginLogic {
	return &UserLoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UserLoginLogic) UserLogin(req *types.LoginRequest) (resp *types.LoginResponse, err error) {
	// 根据用户名查找用户
	user, err := l.svcCtx.UserModel.FindOneByUsername(l.ctx, req.Username)
	if err != nil {
		return nil, err
	}

	// 验证密码是否正确
	password := fmt.Sprintf("%x", md5.Sum([]byte(req.Password)))
	if user.Password != password {
		return nil, fmt.Errorf("用户名或密码错误")
	}

	// 生成 JWT token
	token, err := l.generateToken(user.UserId)
	if err != nil {
		return nil, err
	}

	// 构造响应数据
	resp = &types.LoginResponse{
		Code:    0,
		Message: "登录成功",
		Data: types.LoginData{
			UserId:   user.UserId,
			Token:    token,
			ExpireAt: time.Now().Add(time.Hour * 24 * 7).Unix(), // 7天过期
		},
	}
	return resp, nil
}

// 生成 JWT token
func (l *UserLoginLogic) generateToken(userId int64) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userId,
		"exp":     time.Now().Add(time.Hour * 24 * 7).Unix(), // 7天过期
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 在实际项目中，应该从配置文件中读取密钥
	signedToken, err := token.SignedString([]byte("beer_secret_key"))
	if err != nil {
		return "", err
	}

	return signedToken, nil
}
