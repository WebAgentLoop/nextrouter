package model

// Single-track base-currency top-up tests (money-only):
// money = USD * BillingRate * GroupRatio, 8dp via common.Money* helpers.
// No quota units, no QuotaPerUnit, no bridge conversions.

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mustTopUpDecimal(t *testing.T, s string) decimal.Decimal {
	t.Helper()
	d, err := decimal.NewFromString(s)
	require.NoError(t, err)
	return d
}

func TestMoneyTopup(t *testing.T) {
	savedRate := operation_setting.GetGeneralSetting().BillingRate
	savedRatio := common.TopupGroupRatio2JSONString()
	savedDisplay := operation_setting.GetGeneralSetting().QuotaDisplayType
	t.Cleanup(func() {
		operation_setting.GetGeneralSetting().BillingRate = savedRate
		require.NoError(t, common.UpdateTopupGroupRatioByJSONString(savedRatio))
		operation_setting.GetGeneralSetting().QuotaDisplayType = savedDisplay
	})
	operation_setting.GetGeneralSetting().BillingRate = 1
	operation_setting.GetGeneralSetting().QuotaDisplayType = operation_setting.QuotaDisplayTypeUSD
	require.NoError(t, common.UpdateTopupGroupRatioByJSONString(`{"default":1,"vip":1.1}`))

	t.Run("paid times topup ratio credits money only", func(t *testing.T) {
		for _, tc := range []struct {
			name      string
			display   string
			group     string
			wantMoney string
		}{
			// money = display * ratio * BillingRate, 8dp.
			{name: "vip 1.1 credits 110", display: "100", group: "vip", wantMoney: "110"},
			{name: "default 1.0 passthrough", display: "100", group: "default", wantMoney: "100"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				ratio := common.GetTopupGroupRatio(tc.group)
				got := TopUpMoneyFromDisplayRatio(mustTopUpDecimal(t, tc.display), ratio)
				assert.True(t, mustTopUpDecimal(t, tc.wantMoney).Equal(got), "got %s want %s", got, tc.wantMoney)
				// Direct display path without ratio must also be money-only.
				direct, err := TopUpMoneyFromDisplay(mustTopUpDecimal(t, tc.display))
				require.NoError(t, err)
				assert.True(t, mustTopUpDecimal(t, tc.display).Equal(direct), "direct %s", direct)
			})
		}
	})

	t.Run("group discount scales money only", func(t *testing.T) {
		for _, tc := range []struct {
			name      string
			display   string
			ratio     float64
			rate      float64
			wantMoney string
		}{
			// money = display * ratio * BillingRate, 8dp.
			{name: "group discount 0.8", display: "0.01", ratio: 0.8, rate: 7.2, wantMoney: "0.0576"},
			{name: "group identity", display: "0.2", ratio: 0.8, rate: 1, wantMoney: "0.16"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				operation_setting.GetGeneralSetting().BillingRate = tc.rate
				got := TopUpMoneyFromDisplayRatio(mustTopUpDecimal(t, tc.display), tc.ratio)
				assert.True(t, mustTopUpDecimal(t, tc.wantMoney).Equal(got), "money = %s, want %s", got, tc.wantMoney)
				// Money helper contract: 8dp half-away, no saturation for these cases.
				checked, clamp := common.MoneyFromDecimalChecked(mustTopUpDecimal(t, tc.display).Mul(decimal.NewFromFloat(tc.ratio)).Mul(decimal.NewFromFloat(tc.rate)))
				require.Nil(t, clamp)
				assert.True(t, mustTopUpDecimal(t, tc.wantMoney).Equal(checked))
			})
		}
		operation_setting.GetGeneralSetting().BillingRate = 1
	})

	t.Run("money 8dp rounding is the only lossy step", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			input string
			want  string
		}{
			{name: "trims extra digits", input: "0.05769", want: "0.05769"},
			{name: "half away up", input: "0.05765", want: "0.05765"},
			{name: "tiny half up", input: "0.000000005", want: "0.00000001"},
			{name: "tiny rounds down", input: "0.000000004", want: "0"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				got, clamp := common.MoneyFromDecimalChecked(mustTopUpDecimal(t, tc.input))
				require.Nil(t, clamp)
				assert.True(t, mustTopUpDecimal(t, tc.want).Equal(got), "got %s want %s", got, tc.want)
			})
		}
	})

	t.Run("stripe creem dual consistent money only", func(t *testing.T) {
		operation_setting.GetGeneralSetting().BillingRate = 1
		for _, tc := range []struct {
			name    string
			display string
			group   string
		}{
			{name: "default ratio", display: "10", group: "default"},
			{name: "vip ratio", display: "10", group: "vip"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				ratio := common.GetTopupGroupRatio(tc.group)
				stripeMoney, err := TopUpMoneyFromDisplay(mustTopUpDecimal(t, tc.display).Mul(decimal.NewFromFloat(ratio)))
				require.NoError(t, err)
				creemMoney := TopUpMoneyFromDisplayRatio(mustTopUpDecimal(t, tc.display), ratio)
				assert.True(t, stripeMoney.Equal(creemMoney), "stripe %s vs creem %s", stripeMoney, creemMoney)
			})
		}
	})

	t.Run("max display amount fits wallet", func(t *testing.T) {
		operation_setting.GetGeneralSetting().BillingRate = 1
		maxDisplay := TopUpMaxDisplayAmount()
		// floor(MaxMoney / BillingRate), 0dp.
		assert.True(t, common.MaxMoney.Div(decimal.NewFromInt(1)).Truncate(0).Equal(maxDisplay), "max %s", maxDisplay)
		_, err := TopUpMoneyFromDisplay(maxDisplay)
		require.NoError(t, err)
		// One unit over the max display must fail strict money conversion.
		_, err = TopUpMoneyFromDisplay(maxDisplay.Add(decimal.NewFromInt(1)))
		require.Error(t, err)
	})
}
