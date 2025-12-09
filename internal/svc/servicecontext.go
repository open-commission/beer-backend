// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"beer/internal/config"
	"beer/workspace/mysql"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config              config.Config
	UserModel           mysql.UserModel
	AlertPolicyModel    mysql.AlertPolicyModel
	AlertRecordModel    mysql.AlertRecordModel
	DeviceStatusModel   mysql.DeviceStatusModel
	PurchaseRecordModel mysql.PurchaseRecordModel
	UserBalanceModel    mysql.UserBalanceModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	dsn := "root:1234@tcp(127.0.0.1:3306)/beer?charset=utf8mb4&parseTime=True&loc=Local"
	conn := sqlx.NewMysql(dsn)

	return &ServiceContext{
		Config:              c,
		UserModel:           mysql.NewUserModel(conn),
		AlertPolicyModel:    mysql.NewAlertPolicyModel(conn),
		AlertRecordModel:    mysql.NewAlertRecordModel(conn),
		DeviceStatusModel:   mysql.NewDeviceStatusModel(conn),
		PurchaseRecordModel: mysql.NewPurchaseRecordModel(conn),
		UserBalanceModel:    mysql.NewUserBalanceModel(conn),
	}
}
