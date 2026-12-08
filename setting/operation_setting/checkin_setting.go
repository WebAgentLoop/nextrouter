package operation_setting

import "github.com/QuantumNous/new-api/setting/config"

// CheckinSetting 签到功能配置（单轨本位币：金额均为 base money，8dp）
type CheckinSetting struct {
	Enabled  bool    `json:"enabled"`   // 是否启用签到功能
	MinQuota float64 `json:"min_quota"` // 签到最小奖励（本位币）
	MaxQuota float64 `json:"max_quota"` // 签到最大奖励（本位币）
}

// 默认配置
var checkinSetting = CheckinSetting{
	Enabled:  false, // 默认关闭
	MinQuota: 0.002, // 默认最小奖励 0.002 base（历史 1000 quota units）
	MaxQuota: 0.02,  // 默认最大奖励 0.02 base（历史 10000 quota units）
}

func init() {
	// 注册到全局配置管理器
	config.GlobalConfig.Register("checkin_setting", &checkinSetting)
}

// GetCheckinSetting 获取签到配置
func GetCheckinSetting() *CheckinSetting {
	return &checkinSetting
}

// IsCheckinEnabled 是否启用签到功能
func IsCheckinEnabled() bool {
	return checkinSetting.Enabled
}

// GetCheckinQuotaRange 获取签到奖励范围（本位币）
func GetCheckinQuotaRange() (min, max float64) {
	return checkinSetting.MinQuota, checkinSetting.MaxQuota
}
