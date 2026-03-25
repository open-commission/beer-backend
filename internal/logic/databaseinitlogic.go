// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"beer/internal/svc"
	"beer/internal/types"
	"beer/workspace/sqlite"
	"context"
	"crypto/md5"
	"database/sql"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

type DatabaseInitLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDatabaseInitLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DatabaseInitLogic {
	return &DatabaseInitLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DatabaseInitLogic) DatabaseInit() (resp *types.BaseResponse, err error) {
	// 删除所有数据
	err = l.deleteAllData()
	if err != nil {
		return nil, fmt.Errorf("删除数据失败：%w", err)
	}

	// 添加初始数据
	err = l.insertInitialData()
	if err != nil {
		return nil, fmt.Errorf("添加初始数据失败：%w", err)
	}

	return &types.BaseResponse{
		Code:    0,
		Message: "数据库初始化成功",
	}, nil
}

// deleteAllData 删除所有表的数据
func (l *DatabaseInitLogic) deleteAllData() error {
	// 删除顺序需要考虑外键约束（如果有的话）
	tables := []string{
		"alert_record",
		"purchase_record",
		"user_balance",
		"user",
		"alert_policy",
		"device_status",
	}

	for _, table := range tables {
		query := fmt.Sprintf("DELETE FROM `%s`", table)
		_, err := l.svcCtx.Conn.ExecCtx(l.ctx, query)
		if err != nil {
			return fmt.Errorf("删除表 %s 数据失败：%w", table, err)
		}
	}

	return nil
}

// insertInitialData 插入初始数据
func (l *DatabaseInitLogic) insertInitialData() error {
	now := time.Now().Unix()

	// 1. 插入默认管理员用户（必须第一个插入，userId=1）
	adminUser := &sqlite.User{
		Username: "admin",
		Password: fmt.Sprintf("%x", md5.Sum([]byte("admin123"))),
		Status:   "active",
		Email:    sql.NullString{String: "admin@beer.com", Valid: true},
		Phone:    sql.NullString{String: "13800000000", Valid: true},
	}
	result, err := l.svcCtx.UserModel.Insert(l.ctx, adminUser)
	if err != nil {
		return fmt.Errorf("插入管理员用户失败：%w", err)
	}
	adminUserId, _ := result.LastInsertId()

	// 为管理员用户初始化余额（10000 元）
	adminBalance := &sqlite.UserBalance{
		UserId:  adminUserId,
		Balance: 10000.0,
	}
	_, err = l.svcCtx.UserBalanceModel.Insert(l.ctx, adminBalance)
	if err != nil {
		return fmt.Errorf("插入管理员余额失败：%w", err)
	}

	// 2. 插入初始设备状态
	devices := []struct {
		deviceId    string
		status      string
		temperature float64
		humidity    float64
	}{
		{"device-001", "running", 25.5, 60.0},
		{"device-002", "running", 26.0, 58.0},
		{"device-003", "stopped", 24.0, 62.0},
	}

	for _, d := range devices {
		device := &sqlite.DeviceStatus{
			DeviceId:    d.deviceId,
			Status:      d.status,
			Temperature: sql.NullFloat64{Float64: d.temperature, Valid: true},
			Humidity:    sql.NullFloat64{Float64: d.humidity, Valid: true},
			LastUpdated: sql.NullInt64{Int64: now, Valid: true},
		}
		_, err := l.svcCtx.DeviceStatusModel.Insert(l.ctx, device)
		if err != nil {
			return fmt.Errorf("插入设备状态 %s 失败：%w", d.deviceId, err)
		}
	}

	// 3. 插入初始报警策略
	policies := []struct {
		name      string
		condition string
		threshold float64
		action    string
	}{
		{"高温报警", "temperature >", 35.0, "send_email"},
		{"低温报警", "temperature <", 10.0, "send_sms"},
		{"危险水位报警", "water_level <", 20.0, "send_email"},
		{"高湿报警", "humidity >", 80.0, "send_email"},
		{"低湿报警", "humidity <", 30.0, "send_sms"},
	}

	for _, p := range policies {
		policy := &sqlite.AlertPolicy{
			Name:      p.name,
			Condition: p.condition,
			Threshold: p.threshold,
			Action:    p.action,
		}
		_, err := l.svcCtx.AlertPolicyModel.Insert(l.ctx, policy)
		if err != nil {
			return fmt.Errorf("插入报警策略 %s 失败：%w", p.name, err)
		}
	}

	return nil
}
