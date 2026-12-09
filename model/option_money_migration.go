package model

import (
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/shopspring/decimal"
)

// 单轨本位币：options 表一次性迁移。
//
// 背景：money_ledger_migrations 只覆盖实体表 decimal(24,8) 列，options 表
// 字符串值被遗漏。老值是 quota units（QuotaPerUnit=$1，默认500000）或 USD，
// 升级后被直接当成本位币解释（例如 714000 -> $714,000，放大 50 万倍）。
// 本次迁移一次性回填：
//
//	money = quota_units / legacyUnits（8dp，钳制 [MinMoney,MaxMoney]）
//	base  = usd（trust 阈值、violation 扣费等历史 USD 直接作为本位币）
//
// 幂等：复用 money_ledger_migrations，db_name="options"，table="options"，
// column=option key。已记录则跳过；空表（新装）直接记录跳过。
// legacyUnits 从主库 options 表 key=QuotaPerUnit 读，缺失/非法回退 500000。

const (
	optionsMoneyMigrationDB    = "options"
	optionsMoneyMigrationTable = "options"
)

type optionMoneyKind int

const (
	optionMoneyQuotaUnits optionMoneyKind = iota // quota units -> base
	optionMoneyUSD                               // USD -> base (direct)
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
	legacyUnits := readLegacyQuotaUnitsPerUSD()
	legacyUnitsDec := decimal.NewFromFloat(legacyUnits)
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
				if err := recordMoneyLedgerMigration(optionsMoneyMigrationDB, optionsMoneyMigrationTable, spec.Key); err != nil {
					return err
				}
				continue
			}
			// 有行但反引号查询失败（如 PG），用通用查询重读
			if err2 := DB.Table("options").Where("key = ?", spec.Key).First(&opt).Error; err2 != nil {
				if err := recordMoneyLedgerMigration(optionsMoneyMigrationDB, optionsMoneyMigrationTable, spec.Key); err != nil {
					return err
				}
				continue
			}
		}
		raw := strings.TrimSpace(opt.Value)
		if raw == "" {
			if err := recordMoneyLedgerMigration(optionsMoneyMigrationDB, optionsMoneyMigrationTable, spec.Key); err != nil {
				return err
			}
			continue
		}
		oldDec, err := decimal.NewFromString(raw)
		if err != nil {
			// 非数字（如空或表达式）：不转换，仅记录，避免启动阻塞
			common.SysLog(common.LogText("Warning: options %s value %q is not numeric, skipping base-money migration", spec.Key, opt.Value))
			if err := recordMoneyLedgerMigration(optionsMoneyMigrationDB, optionsMoneyMigrationTable, spec.Key); err != nil {
				return err
			}
			continue
		}
		if oldDec.IsZero() {
			if err := recordMoneyLedgerMigration(optionsMoneyMigrationDB, optionsMoneyMigrationTable, spec.Key); err != nil {
				return err
			}
			continue
		}
		var moneyRaw decimal.Decimal
		switch spec.Kind {
		case optionMoneyQuotaUnits:
			moneyRaw = oldDec.Div(legacyUnitsDec)
		case optionMoneyUSD:
			moneyRaw = oldDec
		}
		money := common.MoneyFromDecimal(moneyRaw)
		newVal := money.String()
		// 通用 UPDATE，兼容 SQLite/MySQL/PG
		if err := DB.Table("options").Where("key = ?", spec.Key).Update("value", newVal).Error; err != nil {
			return err
		}
		common.SysLog(common.LogText("Converted options.%s to base money (divisor %s): %s -> %s", spec.Key, formatLegacyUnitsLiteral(legacyUnits), raw, newVal))
		if err := recordMoneyLedgerMigration(optionsMoneyMigrationDB, optionsMoneyMigrationTable, spec.Key); err != nil {
			return err
		}
	}
	return nil
}
