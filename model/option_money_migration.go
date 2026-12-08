package model

import (
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/shopspring/decimal"
)

// 单轨本位币：options 表一次性迁移。
//
// 背景：money_ledger_migrations 只覆盖实体表 decimal(24,8) 列，options 表
// 字符串值被遗漏。老值是 quota units（500000=$1）或 USD，升级后被直接当成
// 本位币解释（例如 714000 -> $714,000，放大 50 万倍）。本次迁移一次性回填：
//
//	money = quota_units / 500000 * BillingRate（8dp，钳制 [MinMoney,MaxMoney]）
//	base  = usd * BillingRate（trust 阈值，历史 USD -> 本位币）
//
// 幂等：复用 money_ledger_migrations，db_name="options"，table="options"，
// column=option key。已记录则跳过；空表（新装）直接记录跳过。
// BillingRate 快照取 options 表中 general_setting.billing_rate / BillingRate，
// 缺失或非法时回退 1。

const (
	optionsMoneyMigrationDB    = "options"
	optionsMoneyMigrationTable = "options"
	quotaUnitsPerUSD           = 500000.0
)

type optionMoneyKind int

const (
	optionMoneyQuotaUnits optionMoneyKind = iota // quota units -> base
	optionMoneyUSD                               // USD -> base
)

type optionMoneySpec struct {
	Key  string
	Kind optionMoneyKind
}

var optionMoneySpecs = []optionMoneySpec{
	{Key: "QuotaForNewUser", Kind: optionMoneyQuotaUnits},
	{Key: "QuotaForInviter", Kind: optionMoneyQuotaUnits},
	{Key: "QuotaForInvitee", Kind: optionMoneyQuotaUnits},
	{Key: "QuotaRemindThreshold", Kind: optionMoneyQuotaUnits},
	{Key: "quota_setting.trust_quota_usd", Kind: optionMoneyUSD},
	{Key: "checkin_setting.min_quota", Kind: optionMoneyQuotaUnits},
	{Key: "checkin_setting.max_quota", Kind: optionMoneyQuotaUnits},
	{Key: "grok.violation_deduction_amount", Kind: optionMoneyUSD},
}

func readBillingRateFromOptions() float64 {
	if DB == nil {
		return 1
	}
	if !DB.Migrator().HasTable(&Option{}) {
		return operation_setting.GetBillingRate()
	}
	var values []Option
	if err := DB.Table("options").Where("key IN ? OR key IN ?", []string{"general_setting.billing_rate"}, []string{"BillingRate"}).Find(&values).Error; err != nil {
		// 方言差异（PG 引号等）时回退逐个查询
		var dotted, flat string
		if err1 := DB.Table("options").Where("key = ?", "general_setting.billing_rate").Select("value").Scan(&dotted).Error; err1 == nil && strings.TrimSpace(dotted) != "" {
			if f, err2 := decimal.NewFromString(strings.TrimSpace(dotted)); err2 == nil {
				if rate, _ := f.Float64(); rate > 0 {
					return rate
				}
			}
		}
		if err1 := DB.Table("options").Where("key = ?", "BillingRate").Select("value").Scan(&flat).Error; err1 == nil && strings.TrimSpace(flat) != "" {
			if f, err2 := decimal.NewFromString(strings.TrimSpace(flat)); err2 == nil {
				if rate, _ := f.Float64(); rate > 0 {
					return rate
				}
			}
		}
		return operation_setting.GetBillingRate()
	}
	rateStr := ""
	for _, o := range values {
		if o.Key == "general_setting.billing_rate" {
			rateStr = o.Value
			break
		}
	}
	if rateStr == "" {
		for _, o := range values {
			if o.Key == "BillingRate" {
				rateStr = o.Value
				break
			}
		}
	}
	if strings.TrimSpace(rateStr) == "" {
		if r := operation_setting.GetBillingRate(); r > 0 {
			return r
		}
		return 1
	}
	if d, err := decimal.NewFromString(strings.TrimSpace(rateStr)); err == nil {
		if f, _ := d.Float64(); f > 0 {
			return f
		}
	}
	if r := operation_setting.GetBillingRate(); r > 0 {
		return r
	}
	return 1
}

func migrateQuotaOptionsToBaseMoney() error {
	if err := ensureMoneyLedgerMigrationTable(); err != nil {
		return err
	}
	if DB == nil {
		return nil
	}
	if !DB.Migrator().HasTable(&Option{}) {
		return nil
	}
	rate := readBillingRateFromOptions()
	if rate <= 0 {
		rate = 1
	}
	rateDec := decimal.NewFromFloat(rate)
	legacyUnits := decimal.NewFromFloat(quotaUnitsPerUSD)
	for _, spec := range optionMoneySpecs {
		converted, err := hasMoneyLedgerMigration(optionsMoneyMigrationDB, optionsMoneyMigrationTable, spec.Key)
		if err != nil {
			return err
		}
		if converted {
			continue
		}
		var opt Option
		if err := DB.Table("options").Where("key = ?", spec.Key).First(&opt).Error; err != nil {
			// 无行：新装，记录后跳过。方言回退。
			var cnt int64
			if err2 := DB.Table("options").Where("key = ?", spec.Key).Count(&cnt).Error; err2 != nil || cnt == 0 {
				if err := recordMoneyLedgerMigration(optionsMoneyMigrationDB, optionsMoneyMigrationTable, spec.Key, rate); err != nil {
					return err
				}
				continue
			}
			// 有行但反引号查询失败（如 PG），用通用查询重读
			if err2 := DB.Table("options").Where("key = ?", spec.Key).First(&opt).Error; err2 != nil {
				if err := recordMoneyLedgerMigration(optionsMoneyMigrationDB, optionsMoneyMigrationTable, spec.Key, rate); err != nil {
					return err
				}
				continue
			}
		}
		raw := strings.TrimSpace(opt.Value)
		if raw == "" {
			if err := recordMoneyLedgerMigration(optionsMoneyMigrationDB, optionsMoneyMigrationTable, spec.Key, rate); err != nil {
				return err
			}
			continue
		}
		oldDec, err := decimal.NewFromString(raw)
		if err != nil {
			// 非数字（如空或表达式）：不转换，仅记录，避免启动阻塞
			common.SysLog(common.LogText("Warning: options %s value %q is not numeric, skipping base-money migration", spec.Key, opt.Value))
			if err := recordMoneyLedgerMigration(optionsMoneyMigrationDB, optionsMoneyMigrationTable, spec.Key, rate); err != nil {
				return err
			}
			continue
		}
		if oldDec.IsZero() {
			if err := recordMoneyLedgerMigration(optionsMoneyMigrationDB, optionsMoneyMigrationTable, spec.Key, rate); err != nil {
				return err
			}
			continue
		}
		var moneyRaw decimal.Decimal
		switch spec.Kind {
		case optionMoneyQuotaUnits:
			moneyRaw = oldDec.Div(legacyUnits).Mul(rateDec)
		case optionMoneyUSD:
			moneyRaw = oldDec.Mul(rateDec)
		}
		money := common.MoneyFromDecimal(moneyRaw)
		newVal := money.String()
		// 通用 UPDATE，兼容 SQLite/MySQL/PG
		if err := DB.Table("options").Where("key = ?", spec.Key).Update("value", newVal).Error; err != nil {
			return err
		}
		common.SysLog(common.LogText("Converted options.%s to base money (rate %v): %s -> %s", spec.Key, rate, raw, newVal))
		if err := recordMoneyLedgerMigration(optionsMoneyMigrationDB, optionsMoneyMigrationTable, spec.Key, rate); err != nil {
			return err
		}
	}
	return nil
}
