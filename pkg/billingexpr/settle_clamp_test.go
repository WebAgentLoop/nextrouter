package billingexpr_test

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/pkg/billingexpr"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestComputeTieredQuota_ClampOnOverflow guards the billing-safety invariant
// that an oversized tiered settlement saturates at the ledger bound instead of
// wrapping into a credit, and that the saturation event is surfaced on the
// result so callers can record it for admin auditing.
// Single-track: money = USD * BillingRate * GroupRatio (8dp).
func TestComputeTieredQuota_ClampOnOverflow(t *testing.T) {
	// exprOutput = p * 1e12 = 1e21; usd = 1e21 / 1e6 = 1e15 money,
	// which far exceeds MaxMoney and must saturate.
	exprStr := `tier("base", p * 1000000000000)`
	snap := &billingexpr.BillingSnapshot{
		BillingMode: "tiered_expr",
		ExprString:  exprStr,
		ExprHash:    billingexpr.ExprHashString(exprStr),
		GroupRatio:  1.0,
		BillingRate: 1,
	}

	result, err := billingexpr.ComputeTieredQuota(snap, billingexpr.TokenParams{P: 1_000_000_000})
	require.NoError(t, err)

	assert.True(t, common.MaxMoney.Equal(result.ActualMoneyAfterGroup), "oversized money must clamp, never wrap negative: got %s", result.ActualMoneyAfterGroup)
	require.NotNil(t, result.MoneyClamp, "clamp event must be surfaced so it can be audited")
	assert.Equal(t, common.MoneyClampOverflow, result.MoneyClamp.Kind)
	assert.Equal(t, common.MaxMoney.String(), result.MoneyClamp.Clamped)
	// Deterministic table: in-range USD maps exactly to money at 8dp.
	for _, tc := range []struct {
		name      string
		usd       string
		rate      float64
		group     float64
		wantMoney string
	}{
		{"base usd", "0.01", 1, 1, "0.01"},
		{"rate scales", "0.01", 7.2, 1, "0.072"},
		{"group scales", "0.01", 7.2, 0.8, "0.0576"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			usd := decimal.RequireFromString(tc.usd)
			got, clamp := common.MoneyFromDecimalChecked(usd.Mul(decimal.NewFromFloat(tc.rate)).Mul(decimal.NewFromFloat(tc.group)))
			require.Nil(t, clamp)
			assert.True(t, decimal.RequireFromString(tc.wantMoney).Equal(got), "got %s want %s", got, tc.wantMoney)
		})
	}
}

// TestComputeTieredQuota_NoClampInRange confirms an in-range settlement leaves
// MoneyClamp nil, so the audit path is a no-op in the common case.
func TestComputeTieredQuota_NoClampInRange(t *testing.T) {
	exprStr := `tier("base", p * 2 + c * 10)`
	snap := &billingexpr.BillingSnapshot{
		BillingMode: "tiered_expr",
		ExprString:  exprStr,
		ExprHash:    billingexpr.ExprHashString(exprStr),
		GroupRatio:  1.0,
		BillingRate: 1,
	}

	result, err := billingexpr.ComputeTieredQuota(snap, billingexpr.TokenParams{P: 1000, C: 500})
	require.NoError(t, err)
	assert.Nil(t, result.MoneyClamp, "in-range settlement must not report a clamp")
	// cost 7000 -> 0.007 USD * 1 * 1 = 0.007 money.
	assert.True(t, decimal.RequireFromString("0.007").Equal(result.ActualMoneyAfterGroup), "money = %s", result.ActualMoneyAfterGroup)
	assert.True(t, decimal.RequireFromString("0.007").Equal(result.ActualMoneyBeforeGroup), "money = %s", result.ActualMoneyBeforeGroup)
}
