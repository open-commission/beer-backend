// 硬件数据模拟模块
package hardware

import (
	"context"
	"database/sql"
	"math/rand"
	"sync"
	"time"

	"beer/workspace/sqlite"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// HardwareSimulator 硬件数据模拟器
type HardwareSimulator struct {
	conn         sqlx.SqlConn
	deviceModel  sqlite.DeviceStatusModel
	alertModel   sqlite.AlertRecordModel
	stopChan     chan struct{}
	isRunning    bool
	mu           sync.RWMutex
	currentTemp  float64
	currentLevel float64
	flowSpeed    float64
	lastAlertTime map[string]int64 // 记录每个设备的最后报警时间
}

// NewHardwareSimulator 创建硬件模拟器
func NewHardwareSimulator(conn sqlx.SqlConn, deviceModel sqlite.DeviceStatusModel) *HardwareSimulator {
	return &HardwareSimulator{
		conn:          conn,
		deviceModel:   deviceModel,
		alertModel:    sqlite.NewAlertRecordModel(conn),
		stopChan:      make(chan struct{}),
		currentTemp:   25.0,
		currentLevel:  30.0, // 初始水位设为 30%，更容易触发危险水位
		flowSpeed:     2.5,
		lastAlertTime: make(map[string]int64),
	}
}

// Start 启动硬件数据模拟
func (h *HardwareSimulator) Start(ctx context.Context) {
	h.mu.Lock()
	if h.isRunning {
		h.mu.Unlock()
		return
	}
	h.isRunning = true
	h.stopChan = make(chan struct{})
	h.mu.Unlock()

	go h.simulateDataLoop(ctx)
	logx.Info("硬件数据模拟器已启动")
}

// Stop 停止硬件数据模拟
func (h *HardwareSimulator) Stop() {
	h.mu.Lock()
	defer h.mu.Unlock()

	if !h.isRunning {
		return
	}

	close(h.stopChan)
	h.isRunning = false
	logx.Info("硬件数据模拟器已停止")
}

// IsRunning 检查模拟器是否运行中
func (h *HardwareSimulator) IsRunning() bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.isRunning
}

// UpdateDeviceControl 更新设备控制参数
func (h *HardwareSimulator) UpdateDeviceControl(action string, value float64) {
	h.mu.Lock()
	defer h.mu.Unlock()

	switch action {
	case "heat":
		h.currentTemp = value
	case "cool":
		h.currentTemp = value
	case "flow_speed":
		h.flowSpeed = value
	}
}

// simulateDataLoop 模拟数据循环
func (h *HardwareSimulator) simulateDataLoop(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-h.stopChan:
			return
		case <-ticker.C:
			h.updateAndReportData(ctx)
		}
	}
}

// updateAndReportData 更新并上报数据
func (h *HardwareSimulator) updateAndReportData(ctx context.Context) {
	h.mu.Lock()
	// 模拟温度波动（±0.5 度）
	tempVariation := (rand.Float64() - 0.5) * 1.0
	reportedTemp := h.currentTemp + tempVariation

	// 模拟水位自然消耗（每次下降 2-8%）+ 波动（±3%）
	consumption := 2.0 + rand.Float64()*6.0 // 2-8% 的消耗
	levelVariation := (rand.Float64() - 0.5) * 6.0 // ±3% 波动
	reportedLevel := h.currentLevel - consumption + levelVariation
	if reportedLevel < 0 {
		reportedLevel = 0
	}
	if reportedLevel > 100 {
		reportedLevel = 100
	}
	h.currentLevel = reportedLevel

	// 模拟水位状态（开关量）：根据当前水位百分比判断
	waterLevel := "normal"
	if h.currentLevel < 20 {
		waterLevel = "danger"
	}

	// 水位降到 0 时自动补水到 50%
	if h.currentLevel <= 0 {
		h.currentLevel = 50.0
	}

	// 模拟流速波动（±0.2 升/分钟）
	flowVariation := (rand.Float64() - 0.5) * 0.4
	reportedFlow := h.flowSpeed + flowVariation
	if reportedFlow < 0 {
		reportedFlow = 0
	}
	h.mu.Unlock()

	// 更新数据库
	h.updateDeviceStatus(ctx, reportedTemp, waterLevel, reportedFlow)

	// 检查水位报警（开关量，危险状态立刻报警，30 秒冷却）
	h.checkWaterLevelAlert(ctx, waterLevel, "device-001")
}

// updateDeviceStatus 更新设备状态到数据库
func (h *HardwareSimulator) updateDeviceStatus(ctx context.Context, temp float64, waterLevel string, flow float64) {
	// 获取设备
	query := "SELECT device_id, status, temperature, humidity, last_updated FROM device_status LIMIT 1"
	var devices []sqlite.DeviceStatus
	err := h.conn.QueryRowsCtx(ctx, &devices, query)
	if err != nil || len(devices) == 0 {
		return
	}

	device := devices[0]
	device.Temperature = sql.NullFloat64{Float64: temp, Valid: true}
	device.Humidity = sql.NullFloat64{Float64: flow, Valid: true} // 复用 humidity 字段存储流速
	device.LastUpdated = sql.NullInt64{Int64: time.Now().Unix(), Valid: true}

	err = h.deviceModel.Update(ctx, &device)
	if err != nil {
		logx.Errorf("更新设备状态失败：%v", err)
	}
}

// checkWaterLevelAlert 检查水位报警（开关量，危险状态立刻报警，30 秒冷却）
func (h *HardwareSimulator) checkWaterLevelAlert(ctx context.Context, waterLevel string, deviceId string) {
	const alertCooldown = 30 // 30 秒冷却时间

	// 只有危险水位才报警
	if waterLevel != "danger" {
		return
	}

	// 检查冷却时间
	now := time.Now().Unix()
	h.mu.Lock()
	lastTime, exists := h.lastAlertTime[deviceId]
	h.mu.Unlock()

	if exists && now-lastTime < alertCooldown {
		// 还在冷却时间内，不报警
		return
	}

	// 更新最后报警时间
	h.mu.Lock()
	h.lastAlertTime[deviceId] = now
	h.mu.Unlock()

	// 查找水位报警策略
	query := "SELECT policy_id, name, condition, threshold, action FROM alert_policy WHERE condition LIKE 'water_level %%' LIMIT 1"
	var policies []sqlite.AlertPolicy
	err := h.conn.QueryRowsCtx(ctx, &policies, query)
	if err != nil || len(policies) == 0 {
		return
	}

	policy := policies[0]

	// 插入报警记录（水位是开关量，当前值用 0 表示危险，1 表示正常）
	alertRecord := &sqlite.AlertRecord{
		PolicyId:     policy.PolicyId,
		DeviceId:     deviceId,
		Condition:    policy.Condition,
		CurrentValue: 0, // 0 表示危险状态
		Threshold:    policy.Threshold,
		Status:       "pending",
		TriggeredAt:  now,
	}
	_, err = h.alertModel.Insert(ctx, alertRecord)
	if err != nil {
		logx.Errorf("插入水位报警记录失败：%v", err)
	} else {
		logx.Infof("触发水位报警：设备 %s 水位危险", deviceId)
	}
}

// checkAlerts 检查报警（保留原有逻辑用于温度报警）
func (h *HardwareSimulator) checkAlerts(ctx context.Context, temp, level float64) {
	// 查询报警策略
	query := "SELECT policy_id, name, condition, threshold, action FROM alert_policy"
	var policies []sqlite.AlertPolicy
	err := h.conn.QueryRowsCtx(ctx, &policies, query)
	if err != nil {
		return
	}

	now := time.Now().Unix()

	for _, policy := range policies {
		triggered := false
		currentValue := 0.0

		// 根据条件判断是否触发报警
		switch {
		case policy.Condition == "temperature >":
			currentValue = temp
			triggered = temp > policy.Threshold
		case policy.Condition == "temperature <":
			currentValue = temp
			triggered = temp < policy.Threshold
		case policy.Condition == "water_level <":
			currentValue = level
			triggered = level < policy.Threshold
		case policy.Condition == "water_level >":
			currentValue = level
			triggered = level > policy.Threshold
		}

		if triggered {
			// 插入报警记录
			alertRecord := &sqlite.AlertRecord{
				PolicyId:     policy.PolicyId,
				DeviceId:     "device-001",
				Condition:    policy.Condition,
				CurrentValue: currentValue,
				Threshold:    policy.Threshold,
				Status:       "pending",
				TriggeredAt:  now,
			}
			_, err := sqlite.NewAlertRecordModel(h.conn).Insert(ctx, alertRecord)
			if err != nil {
				logx.Errorf("插入报警记录失败：%v", err)
			} else {
				logx.Infof("触发报警：%s, 当前值：%.2f, 阈值：%.2f", policy.Name, currentValue, policy.Threshold)
			}
		}
	}
}
