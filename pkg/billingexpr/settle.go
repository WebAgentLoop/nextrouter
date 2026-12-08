package billingexpr

import (
	"fmt"
	"math"

	"github.com/QuantumNous/new-api/common"
	"github.com/shopspring/decimal"
)

// effectiveRate normalizes a snapshot-carried USD -> base-currency
// multiplier, falling back to 1 for legacy snapshots that predate the
// BillingRate field.
func effectiveRate(rate float64) float64 {
	if math.IsNaN(rate) || math.IsInf(rate, 0) || rate <= 0 {
		return 1
	}
	return rate
}

// usdFromCost converts raw expression output to USD. Task expressions return
// USD directly; ordinary expressions return USD * 1M (i.e. $/1M-tokens
// coefficients, with fixed() scaled by 1M to match).
func usdFromCost(exprOutput float64, snap *BillingSnapshot) decimal.Decimal {
	if snap.TaskUsageBilling {
		return decimal.NewFromFloat(exprOutput)
	}
	return decimal.NewFromFloat(exprOutput).Div(decimal.NewFromInt(1_000_000))
}

// ComputeTieredQuota runs the Expr from a frozen BillingSnapshot against
// actual token counts and returns the settlement result.
func ComputeTieredQuota(snap *BillingSnapshot, params TokenParams) (TieredResult, error) {
	return ComputeTieredQuotaWithRequest(snap, params, RequestInput{})
}

func ComputeTieredQuotaWithRequest(snap *BillingSnapshot, params TokenParams, request RequestInput) (TieredResult, error) {
	if snap.TaskUsageBilling && UsesFixedPricingByHash(snap.ExprString, snap.ExprHash) {
		return TieredResult{}, fmt.Errorf("fixed pricing is not supported for task usage expressions")
	}
	cost, trace, err := RunExprByHashWithRequest(snap.ExprString, snap.ExprHash, params, request)
	if err != nil {
		return TieredResult{}, err
	}

	// Single-track: settle money only.
	// money = USD * BillingRate * GroupRatio (8dp), fail-fast on saturation.
	rate := effectiveRate(snap.BillingRate)
	group := decimal.NewFromFloat(snap.GroupRatio)
	usd := usdFromCost(cost, snap)
	moneyBefore, moneyClamp := common.MoneyFromDecimalChecked(usd.Mul(decimal.NewFromFloat(rate)))
	moneyAfter, moneyAfterClamp := common.MoneyFromDecimalChecked(usd.Mul(decimal.NewFromFloat(rate)).Mul(group))
	if moneyClamp == nil {
		moneyClamp = moneyAfterClamp
	}
	crossed := trace.MatchedTier != snap.EstimatedTier

	result := TieredResult{
		ImageCount:             trace.ImageCount,
		BillingUnit:            trace.BillingUnit,
		FixedPrice:             trace.FixedPrice,
		ActualMoneyBeforeGroup: moneyBefore,
		ActualMoneyAfterGroup:  moneyAfter,
		MatchedTier:            trace.MatchedTier,
		RequestRules:           trace.RequestRules,
		CrossedTier:            crossed,
		MoneyClamp:             moneyClamp,
	}
	if trace.BillingUnit == BillingUnitToken && UsedVarsByHash(snap.ExprString, snap.ExprHash)["img_cr"] {
		result.BillingTokens = &params
	}
	return result, nil
}
