package service

// Single-track money-only billing tests (centralized assertions).
// Ledger: base money decimal(24,8), symbol custom default "$", 8 decimals.
// Actual charge = base price * group ratio; credited = paid * TopupGroupRatio.
// No quota units, no QuotaPerUnit, no bridge conversions.

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/billingexpr"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	hosttypes "github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mustDecimal(t *testing.T, s string) decimal.Decimal {
	t.Helper()
	d, err := decimal.NewFromString(s)
	require.NoError(t, err)
	return d
}

// moneyFor computes single-track money: USD * BillingRate * GroupRatio (8dp).
func moneyFor(t *testing.T, usd decimal.Decimal, rate, group float64) decimal.Decimal {
	t.Helper()
	money, moneyClamp := common.MoneyFromDecimalChecked(usd.Mul(decimal.NewFromFloat(rate)).Mul(decimal.NewFromFloat(group)))
	require.Nil(t, moneyClamp)
	return money
}

func TestMoneyBilling(t *testing.T) {
	gin.SetMode(gin.TestMode)
	require.Equal(t, 1.0, operation_setting.GetBillingRate())

	t.Run("usd rate group precision money only", func(t *testing.T) {
		for _, tc := range []struct {
			name      string
			usd       string
			rate      float64
			group     float64
			wantMoney string
		}{
			{name: "base usd", usd: "0.01", rate: 1, group: 1, wantMoney: "0.01"},
			{name: "billing rate scales money", usd: "0.01", rate: 7.2, group: 1, wantMoney: "0.072"},
			{name: "group discount 0.8", usd: "0.01", rate: 7.2, group: 0.8, wantMoney: "0.0576"},
			{name: "group discount identity", usd: "0.2", rate: 1, group: 0.8, wantMoney: "0.16"},
			{name: "eight decimal rounding", usd: "0.123456789", rate: 1, group: 1, wantMoney: "0.12345679"},
			{name: "zero stays zero", usd: "0", rate: 7.2, group: 0.8, wantMoney: "0"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				money := moneyFor(t, mustDecimal(t, tc.usd), tc.rate, tc.group)
				assert.True(t, mustDecimal(t, tc.wantMoney).Equal(money), "money = %s, want %s", money, tc.wantMoney)
			})
		}
	})

	t.Run("money minor round trip exact", func(t *testing.T) {
		for _, s := range []string{"0", "0.01", "0.072", "0.0576", "123.45678901"} {
			m := mustDecimal(t, s)
			minor := common.MoneyToMinor(m)
			back := common.MinorToMoney(minor)
			assert.True(t, m.Equal(back), "minor round trip %s -> %d -> %s", m, minor, back)
		}
	})

	t.Run("topup credits paid times ratio money only", func(t *testing.T) {
		saved := common.TopupGroupRatio2JSONString()
		t.Cleanup(func() { require.NoError(t, common.UpdateTopupGroupRatioByJSONString(saved)) })
		require.NoError(t, common.UpdateTopupGroupRatioByJSONString(`{"default":1,"vip":1.1}`))

		require.Equal(t, 1.0, common.GetTopupGroupRatio("default"))
		require.Equal(t, 1.1, common.GetTopupGroupRatio("vip"))

		// 到账 = 实付 * 充值倍率：实付 100 本位币，vip 1.1 倍到账 110。
		paid := mustDecimal(t, "100")
		credited := paid.Mul(mustDecimal(t, "1.1"))
		assert.True(t, mustDecimal(t, "110").Equal(credited))

		defaultCredited := paid.Mul(decimal.NewFromFloat(common.GetTopupGroupRatio("default")))
		assert.True(t, paid.Equal(defaultCredited))
	})

	t.Run("text summary money only", func(t *testing.T) {
		ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
		priceData := hosttypes.PriceData{
			ModelPrice: 0.12,
			UsePrice:   true,
			GroupRatioInfo: hosttypes.GroupRatioInfo{
				GroupRatio: 1,
			},
		}
		priceData.AddOtherRatio("n", 3)
		relayInfo := &relaycommon.RelayInfo{
			OriginModelName: "dall-e-3",
			PriceData:       priceData,
			StartTime:       time.Now(),
		}
		usage := &dto.Usage{PromptTokens: 1, TotalTokens: 1}

		summary := calculateTextQuotaSummary(ctx, relayInfo, usage)
		// 0.12 USD * 3 images, group 1 = 0.36 money.
		assert.True(t, mustDecimal(t, "0.36").Equal(summary.Money), "money = %s", summary.Money)
		require.Nil(t, relayInfo.MoneyClamp)
		assert.True(t, summary.Money.GreaterThan(decimal.Zero))
	})

	t.Run("tiered settle money only", func(t *testing.T) {
		expr := `tier("default", p * 2 + c * 10)`
		relayInfo := &relaycommon.RelayInfo{
			TieredBillingSnapshot: &billingexpr.BillingSnapshot{
				BillingMode: "tiered_expr",
				ExprString:  expr,
				ExprHash:    billingexpr.ExprHashString(expr),
				GroupRatio:  1.5,
				BillingRate: 1,
				ExprVersion: billingexpr.ExprVersion(expr),
			},
			PriceData: hosttypes.PriceData{
				GroupRatioInfo: hosttypes.GroupRatioInfo{GroupRatio: 1.5},
			},
		}

		ok, money, result := TryTieredSettle(relayInfo, billingexpr.TokenParams{P: 1000, C: 500})
		require.True(t, ok)
		require.NotNil(t, result)
		// cost 7000 -> 0.007 USD * 1 * 1.5 = 0.0105 money.
		assert.True(t, mustDecimal(t, "0.0105").Equal(money), "money = %s", money)
		assert.True(t, mustDecimal(t, "0.0105").Equal(result.ActualMoneyAfterGroup), "money = %s", result.ActualMoneyAfterGroup)
		assert.True(t, mustDecimal(t, "0.007").Equal(result.ActualMoneyBeforeGroup), "money before group = %s", result.ActualMoneyBeforeGroup)
		require.Nil(t, relayInfo.MoneyClamp)

		other := model.NewLogOther()
		InjectTieredBillingInfo(other, relayInfo, result)
		snapshot := other.Snapshot()
		assert.Equal(t, 1.5, snapshot["group_ratio"])
		assert.Equal(t, 1.0, snapshot["billing_rate"])
		assert.Equal(t, 0.0105, snapshot["money"])
	})
}
