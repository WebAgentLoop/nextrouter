package model

// Phase 4b 账本落库契约测试（本仓唯一允许的新增/扩展测试文件）。
//
// 覆盖：8 位舍入、溢出钳制、负透支合法、老 quota → 本位币迁移公式
// money = quota / 500000 * BillingRate（默认 Rate=1）。
// 生产实现位于 common/money_math.go；DB 列切 decimal(24,8) 与
// 旧桥接删除已落地，本文件先锁定数值契约。

import (
	"math"
	"path/filepath"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func mustLedgerDecimal(t *testing.T, s string) decimal.Decimal {
	t.Helper()
	d, err := decimal.NewFromString(s)
	require.NoError(t, err)
	return d
}

func TestMoneyLedger(t *testing.T) {
	t.Run("rounds to 8 decimals half away", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			input string
			want  string
		}{
			{name: "trims extra digits", input: "1.123456784", want: "1.12345678"},
			{name: "half away up", input: "1.123456785", want: "1.12345679"},
			{name: "negative half away", input: "-1.123456785", want: "-1.12345679"},
			{name: "keeps short scale", input: "1.5", want: "1.5"},
			{name: "tiny half up", input: "0.000000005", want: "0.00000001"},
			{name: "tiny rounds down", input: "0.000000004", want: "0"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				got := common.MoneyFromDecimal(mustLedgerDecimal(t, tc.input))
				assert.True(t, got.Equal(mustLedgerDecimal(t, tc.want)), "input %s: got %s, want %s", tc.input, got.String(), tc.want)
				// 落库精度：小数位永不超 8。
				require.LessOrEqual(t, got.Exponent(), int32(0))
				require.GreaterOrEqual(t, got.Exponent(), int32(-common.MaxMoneyDecimals))
			})
		}
	})

	t.Run("float entry truncates toward zero", func(t *testing.T) {
		assert.True(t, common.MoneyFromFloat(1.123456789).Equal(mustLedgerDecimal(t, "1.12345678")))
		assert.True(t, common.MoneyFromFloat(-1.123456789).Equal(mustLedgerDecimal(t, "-1.12345678")))
	})

	t.Run("overflow saturates with audit clamp", func(t *testing.T) {
		huge := decimal.NewFromInt(2000).Mul(decimal.NewFromFloat(1.8446744073686647e19))
		got := common.MoneyFromDecimal(huge)
		assert.True(t, got.Equal(common.MaxMoney), "got %s", got.String())
		assert.True(t, common.MoneyFromDecimal(huge.Neg()).Equal(common.MinMoney))
		assert.True(t, common.MoneyFromFloat(math.Inf(1)).Equal(common.MaxMoney))
		assert.True(t, common.MoneyFromFloat(math.Inf(-1)).Equal(common.MinMoney))
		assert.True(t, common.MoneyFromFloat(math.NaN()).Equal(decimal.Zero))

		money, clamp := common.MoneyFromDecimalChecked(huge)
		assert.True(t, money.Equal(common.MaxMoney))
		require.NotNil(t, clamp)
		assert.Equal(t, common.MoneyClampOverflow, clamp.Kind)
		assert.Equal(t, common.MaxMoney.String(), clamp.Clamped)
		require.NotNil(t, clamp.AuditMap())
		assert.Contains(t, clamp.Error(), "MoneyFromDecimal")

		// 预扣 fail-fast：Strict 直接返回钳制错误，不让饱和值流入结算。
		_, err := common.MoneyFromDecimalStrict(huge)
		var strictClamp *common.MoneyClamp
		require.ErrorAs(t, err, &strictClamp)
		assert.Equal(t, common.MoneyClampOverflow, strictClamp.Kind)
	})

	t.Run("negative overdraft within range is valid", func(t *testing.T) {
		require.NoError(t, common.ValidateMoney(decimal.Zero))
		require.NoError(t, common.ValidateMoney(mustLedgerDecimal(t, "-5.5")))
		require.NoError(t, common.ValidateMoney(common.MaxMoney))
		require.NoError(t, common.ValidateMoney(common.MinMoney))
		require.Error(t, common.ValidateMoney(common.MaxMoney.Add(mustLedgerDecimal(t, "0.00000001"))))
		require.Error(t, common.ValidateMoney(common.MinMoney.Sub(mustLedgerDecimal(t, "0.00000001"))))
	})

	// SQLite boot-level migration: fresh boots record every column, legacy
	// int columns convert once (money = quota/500000*rate) and stay stable,
	// ambiguous decimal-with-data blocks startup instead of re-scaling.
	t.Run("sqlite boot migration", func(t *testing.T) {
		setupBootDB := func(t *testing.T, schema func(db *gorm.DB)) {
			t.Helper()
			dir := t.TempDir()
			sqlitePath := filepath.Join(dir, "boot.db")
			if schema != nil {
				seed, err := gorm.Open(sqlite.Open(sqlitePath), &gorm.Config{})
				require.NoError(t, err)
				schema(seed)
				sqlDB, err := seed.DB()
				require.NoError(t, err)
				require.NoError(t, sqlDB.Close())
			}
			oldDB, oldLogDB := DB, LOG_DB
			oldSQLitePath := common.SQLitePath
			oldMain, oldLog := common.MainDatabaseType(), common.LogDatabaseType()
			oldMaster := common.IsMasterNode
			oldRate := operation_setting.GetGeneralSetting().BillingRate
			t.Setenv("SQL_DSN", "")
			t.Setenv("LOG_SQL_DSN", "")
			common.SQLitePath = sqlitePath
			// The test binary never calls common.InitEnv, so IsMasterNode is
			// the false zero value; boot the harness as the master node or
			// InitDB skips migrations entirely.
			common.IsMasterNode = true
			operation_setting.GetGeneralSetting().BillingRate = 7.2
			t.Cleanup(func() {
				if DB != nil && DB != oldDB {
					if sqlDB, err := DB.DB(); err == nil {
						_ = sqlDB.Close()
					}
				}
				if LOG_DB != nil && LOG_DB != DB && LOG_DB != oldLogDB {
					if sqlDB, err := LOG_DB.DB(); err == nil {
						_ = sqlDB.Close()
					}
				}
				DB, LOG_DB = oldDB, oldLogDB
				common.SQLitePath = oldSQLitePath
				common.SetDatabaseTypes(oldMain, oldLog)
				common.IsMasterNode = oldMaster
				operation_setting.GetGeneralSetting().BillingRate = oldRate
			})
		}
		bootTwice := func(t *testing.T) {
			t.Helper()
			require.NoError(t, InitDB())
			require.NoError(t, InitLogDB())
			require.NoError(t, InitDB())
			require.NoError(t, InitLogDB())
		}
		moneyOf := func(t *testing.T, table, column string, id int) decimal.Decimal {
			t.Helper()
			var value decimal.Decimal
			require.NoError(t, DB.Table(table).Where("id = ?", id).Select(column).Scan(&value).Error)
			return value
		}

		t.Run("resolves real table names", func(t *testing.T) {
			setupBootDB(t, nil)
			name, err := moneyLedgerTableName(DB, &QuotaData{})
			require.NoError(t, err)
			require.Equal(t, "quota_data", name)
			name, err = moneyLedgerTableName(DB, &Midjourney{})
			require.NoError(t, err)
			require.Equal(t, "midjourneys", name)
		})

		t.Run("fresh boots twice and records every column", func(t *testing.T) {
			setupBootDB(t, nil)
			bootTwice(t)
			var count int64
			require.NoError(t, DB.Model(&MoneyLedgerMigration{}).Count(&count).Error)
			require.Equal(t, int64(len(moneyLedgerDecimalColumns)+len(optionMoneySpecs)), count)
		})

		t.Run("legacy ints convert once and stay stable", func(t *testing.T) {
			setupBootDB(t, func(db *gorm.DB) {
				statements := []string{
					`CREATE TABLE users (id integer primary key, username varchar(20), password varchar(128) NOT NULL DEFAULT '', quota bigint, used_quota bigint, aff_quota bigint, aff_history bigint)`,
					`INSERT INTO users (id, quota, used_quota, aff_quota, aff_history) VALUES (1, 500000, 1000000, 0, -500000), (2, 1000000000000000, -1000000000000000, 0, 0)`,
					`CREATE TABLE tokens (id integer primary key, remain_quota integer, used_quota integer)`,
					`INSERT INTO tokens (id, remain_quota, used_quota) VALUES (1, 500000, 0)`,
					`CREATE TABLE quota_data (id integer primary key, quota integer)`,
					`INSERT INTO quota_data (id, quota) VALUES (1, 250000)`,
					`CREATE TABLE logs (id integer primary key, quota bigint)`,
					`INSERT INTO logs (id, quota) VALUES (1, 500000)`,
					`CREATE TABLE checkins (id integer primary key, user_id integer NOT NULL DEFAULT 0, checkin_date varchar(10) NOT NULL DEFAULT '', quota_awarded integer)`,
					`INSERT INTO checkins (id, quota_awarded) VALUES (1, 1000000)`,
					`CREATE TABLE subscription_plans (id integer primary key, title varchar(128) NOT NULL DEFAULT '', price_amount decimal(10,6) NOT NULL DEFAULT 0, total_amount bigint NOT NULL DEFAULT 0)`,
					`INSERT INTO subscription_plans (id, price_amount, total_amount) VALUES (1, 9.99, 1000000)`,
					`CREATE TABLE top_ups (id integer primary key, amount bigint, money real)`,
					`INSERT INTO top_ups (id, amount, money) VALUES (1, 500000, 5.5)`,
					`CREATE TABLE redemptions (id integer primary key, quota integer)`,
					`INSERT INTO redemptions (id, quota) VALUES (1, -500000)`,
					`CREATE TABLE channels (id integer primary key, ` + "`key`" + ` varchar(255) NOT NULL DEFAULT '', used_quota bigint)`,
					`INSERT INTO channels (id, used_quota) VALUES (1, 500000)`,
					`CREATE TABLE tasks (id integer primary key, quota integer)`,
					`INSERT INTO tasks (id, quota) VALUES (1, 1)`,
					`CREATE TABLE midjourneys (id integer primary key, quota integer)`,
					`INSERT INTO midjourneys (id, quota) VALUES (1, 500000)`,
					`CREATE TABLE subscription_orders (id integer primary key, money real)`,
					`INSERT INTO subscription_orders (id, money) VALUES (1, 12.5)`,
					`CREATE TABLE user_subscriptions (id integer primary key, amount_total bigint, amount_used bigint)`,
					`INSERT INTO user_subscriptions (id, amount_total, amount_used) VALUES (1, 500000, 250000)`,
					`CREATE TABLE subscription_pre_consume_records (id integer primary key, pre_consumed bigint)`,
					`INSERT INTO subscription_pre_consume_records (id, pre_consumed) VALUES (1, 500000)`,
				}
				for _, stmt := range statements {
					require.NoError(t, db.Exec(stmt).Error, stmt)
				}
			})
			bootTwice(t)
			// rate snapshot is 7.2 in this harness.
			require.True(t, mustLedgerDecimal(t, "7.2").Equal(moneyOf(t, "users", "quota", 1)), "users.quota")
			require.True(t, mustLedgerDecimal(t, "14.4").Equal(moneyOf(t, "users", "used_quota", 1)), "users.used_quota")
			require.True(t, decimal.Zero.Equal(moneyOf(t, "users", "aff_quota", 1)), "users.aff_quota")
			require.True(t, mustLedgerDecimal(t, "-7.2").Equal(moneyOf(t, "users", "aff_history", 1)), "users.aff_history")
			// Overflow saturates at the ledger bound; SQLite REAL cannot hold
			// the 8dp bound exactly, so the audit asserts the bound floor.
			require.True(t, moneyOf(t, "users", "quota", 2).GreaterThanOrEqual(decimal.NewFromInt(999999999)), "clamp overflow, got %s", moneyOf(t, "users", "quota", 2))
			require.True(t, moneyOf(t, "users", "used_quota", 2).LessThanOrEqual(decimal.NewFromInt(-999999999)), "clamp underflow, got %s", moneyOf(t, "users", "used_quota", 2))
			require.True(t, mustLedgerDecimal(t, "7.2").Equal(moneyOf(t, "tokens", "remain_quota", 1)), "tokens.remain_quota")
			require.True(t, decimal.Zero.Equal(moneyOf(t, "tokens", "used_quota", 1)), "tokens.used_quota stays zero")
			require.True(t, mustLedgerDecimal(t, "3.6").Equal(moneyOf(t, "quota_data", "quota", 1)), "quota_data.quota (wrong name quota_datas must not skip this)")
			require.True(t, mustLedgerDecimal(t, "7.2").Equal(moneyOf(t, "logs", "quota", 1)), "logs.quota")
			require.True(t, mustLedgerDecimal(t, "14.4").Equal(moneyOf(t, "checkins", "quota_awarded", 1)), "checkins.quota_awarded")
			require.True(t, mustLedgerDecimal(t, "9.99").Equal(moneyOf(t, "subscription_plans", "price_amount", 1)), "price_amount is display money, preserved")
			require.True(t, mustLedgerDecimal(t, "14.4").Equal(moneyOf(t, "subscription_plans", "total_amount", 1)), "subscription_plans.total_amount")
			require.True(t, decimal.NewFromInt(500000).Equal(moneyOf(t, "top_ups", "amount", 1)), "top_ups.amount preserved (mixed legacy semantics)")
			require.True(t, mustLedgerDecimal(t, "5.5").Equal(moneyOf(t, "top_ups", "money", 1)), "top_ups.money preserved")
			require.True(t, mustLedgerDecimal(t, "-7.2").Equal(moneyOf(t, "redemptions", "quota", 1)), "redemptions.quota")
			require.True(t, mustLedgerDecimal(t, "7.2").Equal(moneyOf(t, "channels", "used_quota", 1)), "channels.used_quota")
			require.True(t, mustLedgerDecimal(t, "0.0000144").Equal(moneyOf(t, "tasks", "quota", 1)), "tasks.quota")
			require.True(t, mustLedgerDecimal(t, "7.2").Equal(moneyOf(t, "midjourneys", "quota", 1)), "midjourneys.quota (wrong name midjourneies must not skip this)")
			require.True(t, mustLedgerDecimal(t, "12.5").Equal(moneyOf(t, "subscription_orders", "money", 1)), "subscription_orders.money preserved")
			require.True(t, mustLedgerDecimal(t, "7.2").Equal(moneyOf(t, "user_subscriptions", "amount_total", 1)), "user_subscriptions.amount_total")
			require.True(t, mustLedgerDecimal(t, "3.6").Equal(moneyOf(t, "user_subscriptions", "amount_used", 1)), "user_subscriptions.amount_used")
			require.True(t, mustLedgerDecimal(t, "7.2").Equal(moneyOf(t, "subscription_pre_consume_records", "pre_consumed", 1)), "pre_consumed")
		})

		t.Run("decimal with data but no record blocks startup", func(t *testing.T) {
			setupBootDB(t, func(db *gorm.DB) {
				require.NoError(t, db.Exec(`CREATE TABLE users (id integer primary key, quota decimal(24,8) DEFAULT 0, used_quota decimal(24,8) DEFAULT 0, aff_quota decimal(24,8) DEFAULT 0, aff_history decimal(24,8) DEFAULT 0)`).Error)
				require.NoError(t, db.Exec(`INSERT INTO users (id, quota) VALUES (1, 500000)`).Error)
			})
			err := InitDB()
			require.Error(t, err)
			require.Contains(t, err.Error(), "blocked")
		})

		t.Run("options migrate legacy quota to base money once", func(t *testing.T) {
			// options 表存量回填：quota units /500000*rate，trust USD*rate，空表仅记录。
			// rate 快照 7.2（setupBootDB 固定），验证一次转换 + 二次启动不重复缩放。
			setupBootDB(t, func(db *gorm.DB) {
				require.NoError(t, db.Exec(`CREATE TABLE options ("key" varchar(255) PRIMARY KEY, value varchar(255))`).Error)
				require.NoError(t, db.Exec(`INSERT INTO options ("key", value) VALUES
					('QuotaForNewUser', '714000'),
					('QuotaForInviter', '143000'),
					('QuotaForInvitee', '71500'),
					('QuotaRemindThreshold', '1000'),
					('quota_setting.trust_quota_usd', '10'),
					('checkin_setting.min_quota', '1000'),
					('checkin_setting.max_quota', '10000'),
					('grok.violation_deduction_amount', '0.05'),
					('general_setting.billing_rate', '7.2')`).Error)
			})
			bootTwice(t)
			optionValue := func(t *testing.T, key string) string {
				t.Helper()
				var v string
				require.NoError(t, DB.Table("options").Where("key = ?", key).Select("value").Scan(&v).Error)
				return v
			}
			// 714000/500000*7.2=10.2816 等：一次性 base money。
			require.Equal(t, "10.2816", optionValue(t, "QuotaForNewUser"))
			require.Equal(t, "2.0592", optionValue(t, "QuotaForInviter"))
			require.Equal(t, "1.0296", optionValue(t, "QuotaForInvitee"))
			require.Equal(t, "0.0144", optionValue(t, "QuotaRemindThreshold"))
			require.Equal(t, "72", optionValue(t, "quota_setting.trust_quota_usd"))
			require.Equal(t, "0.0144", optionValue(t, "checkin_setting.min_quota"))
			require.Equal(t, "0.144", optionValue(t, "checkin_setting.max_quota"))
			require.Equal(t, "0.36", optionValue(t, "grok.violation_deduction_amount"))
			var count int64
			require.NoError(t, DB.Model(&MoneyLedgerMigration{}).Where("db_name = ?", "options").Count(&count).Error)
			require.Equal(t, int64(len(optionMoneySpecs)), count)
		})
	})

	t.Run("legacy migration quota to base money", func(t *testing.T) {
		// 存量一次性转换：money = quota / 500000 * BillingRate 快照，默认 Rate=1。
		// Historical migration one-time: quota units no longer exist in prod;
		// this locks the numeric contract via MoneyFromDecimalChecked (money-only).
		for _, tc := range []struct {
			name  string
			quota string
			rate  float64
			want  string
		}{
			{name: "default rate 1", quota: "500000", rate: 1, want: "1"},
			{name: "zero stays zero", quota: "0", rate: 1, want: "0"},
			{name: "negative migrates", quota: "-500000", rate: 1, want: "-1"},
			{name: "rate snapshot 7.2", quota: "500000", rate: 7.2, want: "7.2"},
			{name: "tiny unit rounds to 8dp", quota: "1", rate: 1, want: "0.000002"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				legacyQuota := mustLedgerDecimal(t, tc.quota)
				moneyRaw := legacyQuota.Div(mustLedgerDecimal(t, "500000")).Mul(decimal.NewFromFloat(tc.rate))
				got, clamp := common.MoneyFromDecimalChecked(moneyRaw)
				require.Nil(t, clamp)
				assert.True(t, got.Equal(mustLedgerDecimal(t, tc.want)), "quota %s rate %v: got %s, want %s", tc.quota, tc.rate, got.String(), tc.want)
			})
		}
	})
}
