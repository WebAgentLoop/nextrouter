package operation_setting

import (
	"fmt"
	"math"
	"strconv"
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
	// code MUST use BaseCurrencySymbol/BillingRate instead; do not add new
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
	// BillingRate is the USD -> base-currency multiplier (default 1, meaning
	// the base currency is USD). GroupRatio/GroupGroupRatio stay pure discount
	// coefficients (actual = base * group ratio) and TopupGroupRatio stays a
	// pure top-up coefficient (credited = paid * top-up ratio); this rate only
	// converts the USD base price into the base currency.
	BillingRate float64 `json:"billing_rate"`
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
	BillingRate:                1.0,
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
// quota-display UI. New ledger code MUST use GetBillingRate.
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

// GetBillingRate returns the USD -> base-currency multiplier, falling back to
// 1 for unset or invalid values.
func GetBillingRate() float64 {
	rate := generalSetting.BillingRate
	if math.IsNaN(rate) || math.IsInf(rate, 0) || rate <= 0 {
		return 1
	}
	return rate
}

// ValidateGeneralSettingOption validates base-currency settings before they
// are persisted. It accepts both dotted config keys
// ("general_setting.base_currency_symbol", "general_setting.billing_rate")
// and the flat OptionMap aliases ("BaseCurrencySymbol", "BillingRate").
// Legacy quota-display keys are intentionally not validated here: they stay
// read-only compatible and must not gain new writers.
func ValidateGeneralSettingOption(key, value string) error {
	symbolKey := false
	rateKey := false
	if after, ok := strings.CutPrefix(key, "general_setting."); ok {
		switch after {
		case "base_currency_symbol":
			symbolKey = true
		case "billing_rate":
			rateKey = true
		}
	} else {
		switch key {
		case "BaseCurrencySymbol":
			symbolKey = true
		case "BillingRate":
			rateKey = true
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
	if rateKey {
		rate, err := strconv.ParseFloat(value, 64)
		if err != nil || math.IsNaN(rate) || math.IsInf(rate, 0) || rate <= 0 {
			return fmt.Errorf("%s must be a finite number greater than zero", key)
		}
		return nil
	}
	return nil
}
