package model

// Phase 4b 账本落库契约测试（本仓唯一允许的新增/扩展测试文件）。
//
// 覆盖：8 位舍入、溢出钳制、负透支合法、老 quota → 本位币迁移公式
// money = quota / 500000 * BillingRate（默认 Rate=1）。
// 生产实现位于 common/money_math.go；DB 列切 decimal(24,8) 与
// 旧桥接删除已落地，本文件先锁定数值契约。

import (
	"math"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
