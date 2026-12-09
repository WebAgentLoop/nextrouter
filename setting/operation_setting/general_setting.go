package operation_setting

import (
	"fmt"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/config"
)

// 额度展示类型
const (
	QuotaDisplayTypeUSD    = "USD"
	QuotaDisplayTypeCNY    = "CNY"
	QuotaDisplayTypeTokens = "TOKENS"
	QuotaDisplayTypeCustom = "CUSTOM"
)

type GeneralSetting struct {
	DocsLink            string `json:"docs_link"`
	PingIntervalEnabled bool   `json:"ping_interval_enabled"`
	PingIntervalSeconds int    `json:"ping_interval_seconds"`
	// Deprecated: QuotaDisplayType and the Custom* fields below are retained
	// for read-only compatibility with the legacy quota-display UI. New ledger
	// code MUST use BaseCurrencySymbol; do not add new
	// branches on these values. TOKENS remains accepted but is frozen.
	// 当前站点额度展示类型：USD / CNY / TOKENS
	QuotaDisplayType string `json:"quota_display_type"`
	// 自定义货币符号，用于 CUSTOM 展示类型
	CustomCurrencySymbol string `json:"custom_currency_symbol"`
	// 自定义货币与美元汇率（1 USD = X Custom）
	CustomCurrencyExchangeRate float64 `json:"custom_currency_exchange_rate"`
	// BaseCurrencySymbol is the ledger display symbol (default "$").
	// Administrators may customize it; amounts are stored as base-currency
	// decimals and shown as "<symbol><amount>".
	BaseCurrencySymbol string `json:"base_currency_symbol"`
}

// 默认配置
var generalSetting = GeneralSetting{
	DocsLink:                   "https://docs.newapi.pro",
	PingIntervalEnabled:        false,
	PingIntervalSeconds:        60,
	QuotaDisplayType:           QuotaDisplayTypeUSD,
	CustomCurrencySymbol:       "¤",
	CustomCurrencyExchangeRate: 1.0,
	BaseCurrencySymbol:         common.DefaultBaseCurrencySymbol,
}

func init() {
	// 注册到全局配置管理器
	config.GlobalConfig.Register("general_setting", &generalSetting)
}

func GetGeneralSetting() *GeneralSetting {
	return &generalSetting
}

// IsCurrencyDisplay 是否以货币形式展示（美元或人民币）
func IsCurrencyDisplay() bool {
	return generalSetting.QuotaDisplayType != QuotaDisplayTypeTokens
}

// IsCNYDisplay 是否以人民币展示
func IsCNYDisplay() bool {
	return generalSetting.QuotaDisplayType == QuotaDisplayTypeCNY
}

// GetQuotaDisplayType 返回额度展示类型
func GetQuotaDisplayType() string {
	return generalSetting.QuotaDisplayType
}

// GetCurrencySymbol 返回当前展示类型对应符号
// Deprecated: retained for read-only compatibility with the legacy
// quota-display UI. New ledger code MUST use GetBaseCurrencySymbol.
func GetCurrencySymbol() string {
	switch generalSetting.QuotaDisplayType {
	case QuotaDisplayTypeUSD:
		return "$"
	case QuotaDisplayTypeCNY:
		return "¥"
	case QuotaDisplayTypeCustom:
		if generalSetting.CustomCurrencySymbol != "" {
			return generalSetting.CustomCurrencySymbol
		}
		return "¤"
	default:
		return ""
	}
}

// GetUsdToCurrencyRate 返回 1 USD = X <currency> 的 X（TOKENS 不适用）
// Deprecated: retained for read-only compatibility with the legacy
// quota-display UI.
func GetUsdToCurrencyRate(usdToCny float64) float64 {
	switch generalSetting.QuotaDisplayType {
	case QuotaDisplayTypeUSD:
		return 1
	case QuotaDisplayTypeCNY:
		return usdToCny
	case QuotaDisplayTypeCustom:
		if generalSetting.CustomCurrencyExchangeRate > 0 {
			return generalSetting.CustomCurrencyExchangeRate
		}
		return 1
	default:
		return 1
	}
}

// GetBaseCurrencySymbol returns the ledger display symbol, falling back to
// the default when unset.
func GetBaseCurrencySymbol() string {
	if strings.TrimSpace(generalSetting.BaseCurrencySymbol) != "" {
		return generalSetting.BaseCurrencySymbol
	}
	return common.DefaultBaseCurrencySymbol
}

func ValidateGeneralSettingOption(key, value string) error {
	symbolKey := false
	if after, ok := strings.CutPrefix(key, "general_setting."); ok {
		switch after {
		case "base_currency_symbol":
			symbolKey = true
		}
	} else {
		switch key {
		case "BaseCurrencySymbol":
			symbolKey = true
		}
	}
	if symbolKey {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("base currency symbol must not be empty")
		}
		if len([]rune(value)) > 8 {
			return fmt.Errorf("base currency symbol must be at most 8 characters")
		}
		return nil
	}
	return nil
}
