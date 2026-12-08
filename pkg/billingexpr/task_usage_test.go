package billingexpr

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTaskUsageExpressionUsesFactsAndTaskQuotaConversion(t *testing.T) {
	expression := `tier("1080p", u("seconds") * (u("resolution") == "1080p" ? 0.4 : 0.2))`
	cost, trace, err := RunExprWithRequest(expression, TokenParams{}, RequestInput{Usage: map[string]any{"seconds": 10.0, "resolution": "1080p"}})
	require.NoError(t, err)
	assert.Equal(t, 4.0, cost)
	assert.Equal(t, "1080p", trace.MatchedTier)
	// Single-track: money = USD * BillingRate * GroupRatio (8dp).
	// Task usage expressions return USD directly: 4 USD * 1 * 2 = 8 money.
	result, err := ComputeTieredQuotaWithRequest(&BillingSnapshot{ExprString: expression, ExprHash: ExprHashString(expression), GroupRatio: 2, BillingRate: 1, ExprVersion: 1, TaskUsageBilling: true}, TokenParams{}, RequestInput{Usage: map[string]any{"seconds": 10.0, "resolution": "1080p"}})
	require.NoError(t, err)
	want, moneyClamp := common.MoneyFromDecimalChecked(decimal.NewFromFloat(4.0).Mul(decimal.NewFromFloat(1)).Mul(decimal.NewFromFloat(2)))
	require.Nil(t, moneyClamp)
	assert.True(t, want.Equal(result.ActualMoneyAfterGroup), "money = %s, want %s", result.ActualMoneyAfterGroup, want)
	require.Nil(t, result.MoneyClamp)
}
