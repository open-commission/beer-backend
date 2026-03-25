// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"context"
	"crypto/md5"
	"database/sql"
	"fmt"

	"beer/internal/config"
	"beer/internal/hardware"
	"beer/workspace/sqlite"

	_ "modernc.org/sqlite"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config              config.Config
	Conn                sqlx.SqlConn
	UserModel           sqlite.UserModel
	AlertPolicyModel    sqlite.AlertPolicyModel
	AlertRecordModel    sqlite.AlertRecordModel
	DeviceStatusModel   sqlite.DeviceStatusModel
	PurchaseRecordModel sqlite.PurchaseRecordModel
	UserBalanceModel    sqlite.UserBalanceModel
	HardwareSimulator   *hardware.HardwareSimulator
}

func NewServiceContext(c config.Config) *ServiceContext {
	dsn := "file:beer.db?_foreign_keys=on"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		panic(err)
	}
	conn := sqlx.NewSqlConnFromDB(db)

	ctx := context.Background()

	// 自动初始化数据库表和默认管理员用户
	initDatabaseTables(db)
	initAdminUser(ctx, conn, sqlite.NewUserModel(conn), sqlite.NewUserBalanceModel(conn))

	// 创建硬件模拟器
	hardwareSimulator := hardware.NewHardwareSimulator(conn, sqlite.NewDeviceStatusModel(conn))

	return &ServiceContext{
		Config:              c,
		Conn:                conn,
		UserModel:           sqlite.NewUserModel(conn),
		AlertPolicyModel:    sqlite.NewAlertPolicyModel(conn),
		AlertRecordModel:    sqlite.NewAlertRecordModel(conn),
		DeviceStatusModel:   sqlite.NewDeviceStatusModel(conn),
		PurchaseRecordModel: sqlite.NewPurchaseRecordModel(conn),
		UserBalanceModel:    sqlite.NewUserBalanceModel(conn),
		HardwareSimulator:   hardwareSimulator,
	}
}

// initDatabaseTables 自动初始化数据库表
func initDatabaseTables(db *sql.DB) {
	schema := `
	-- 用户表
	CREATE TABLE IF NOT EXISTS user (
		user_id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL UNIQUE,
		password TEXT NOT NULL,
		email TEXT,
		phone TEXT,
		status TEXT DEFAULT 'active',
		created_at INTEGER,
		updated_at INTEGER
	);

	-- 用户余额表
	CREATE TABLE IF NOT EXISTS user_balance (
		user_id INTEGER PRIMARY KEY,
		balance REAL DEFAULT 0.0,
		updated_at INTEGER,
		FOREIGN KEY (user_id) REFERENCES user(user_id)
	);

	-- 购买记录表
	CREATE TABLE IF NOT EXISTS purchase_record (
		record_id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		beer_type TEXT NOT NULL,
		quantity INTEGER DEFAULT 0,
		amount REAL DEFAULT 0.0,
		purchase_time INTEGER,
		FOREIGN KEY (user_id) REFERENCES user(user_id)
	);

	-- 设备状态表
	CREATE TABLE IF NOT EXISTS device_status (
		device_id TEXT PRIMARY KEY,
		status TEXT DEFAULT 'stopped',
		temperature REAL,
		humidity REAL,
		last_updated INTEGER
	);

	-- 报警策略表
	CREATE TABLE IF NOT EXISTS alert_policy (
		policy_id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		condition TEXT NOT NULL,
		threshold REAL DEFAULT 0.0,
		action TEXT NOT NULL,
		created_at INTEGER,
		updated_at INTEGER
	);

	-- 报警记录表
	CREATE TABLE IF NOT EXISTS alert_record (
		alert_id INTEGER PRIMARY KEY AUTOINCREMENT,
		policy_id INTEGER NOT NULL,
		device_id TEXT NOT NULL,
		condition TEXT NOT NULL,
		current_value REAL DEFAULT 0.0,
		threshold REAL DEFAULT 0.0,
		status TEXT DEFAULT 'pending',
		triggered_at INTEGER,
		handled_at INTEGER,
		handler TEXT,
		action TEXT,
		remark TEXT,
		FOREIGN KEY (policy_id) REFERENCES alert_policy(policy_id),
		FOREIGN KEY (device_id) REFERENCES device_status(device_id)
	);

	-- 创建索引
	CREATE INDEX IF NOT EXISTS idx_purchase_record_user_id ON purchase_record(user_id);
	CREATE INDEX IF NOT EXISTS idx_purchase_record_purchase_time ON purchase_record(purchase_time);
	CREATE INDEX IF NOT EXISTS idx_alert_record_policy_id ON alert_record(policy_id);
	CREATE INDEX IF NOT EXISTS idx_alert_record_status ON alert_record(status);
	CREATE INDEX IF NOT EXISTS idx_user_username ON user(username);
	`

	_, err := db.Exec(schema)
	if err != nil {
		fmt.Printf("创建数据库表失败：%v\n", err)
		return
	}
	fmt.Println("数据库表已创建")
}

// initAdminUser 自动初始化默认管理员用户
func initAdminUser(ctx context.Context, conn sqlx.SqlConn, userModel sqlite.UserModel, balanceModel sqlite.UserBalanceModel) {
	// 尝试查找 admin 用户
	user, err := userModel.FindOneByUsername(ctx, "admin")
	if err == nil && user != nil {
		// admin 用户已存在
		return
	}

	// 创建 admin 用户
	password := fmt.Sprintf("%x", md5.Sum([]byte("admin123")))
	adminUser := &sqlite.User{
		Username: "admin",
		Password: password,
		Status:   "active",
		Email:    sql.NullString{String: "admin@beer.com", Valid: true},
		Phone:    sql.NullString{String: "13800000000", Valid: true},
	}

	result, err := userModel.Insert(ctx, adminUser)
	if err != nil {
		fmt.Printf("创建 admin 用户失败：%v\n", err)
		return
	}

	userId, _ := result.LastInsertId()

	// 创建用户余额（10000 元）
	adminBalance := &sqlite.UserBalance{
		UserId:  userId,
		Balance: 10000.0,
	}
	_, err = balanceModel.Insert(ctx, adminBalance)
	if err != nil {
		fmt.Printf("创建 admin 用户余额失败：%v\n", err)
		return
	}

	fmt.Println("默认管理员用户已创建：admin / admin123")
}
