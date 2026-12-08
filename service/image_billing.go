package service

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/pkg/billingexpr"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

// PrepareImageBillingForRequest reserves the effective outbound image quantity
// before each attempt, including channel retries and parameter overrides. The
// client request body stays frozen; only the independent quantity is refreshed.
// Single-track: money only (base currency, 8dp), fail-fast on saturation.
func PrepareImageBillingForRequest(c *gin.Context, info *relaycommon.RelayInfo, count int) *types.NewAPIError {
	if count < 1 || count > dto.MaxImageN {
		return types.NewErrorWithStatusCode(fmt.Errorf("image_count must be an integer between 1 and %d", dto.MaxImageN), types.ErrorCodeInvalidRequest, http.StatusBadRequest, types.ErrOptionWithSkipRetry())
	}
	info.ImageRequestCount = count
	var moneyStored decimal.Decimal
	rate := operation_setting.GetBillingRate()
	groupRatio := info.PriceData.GroupRatioInfo.GroupRatio
	if snap := info.TieredBillingSnapshot; snap != nil && snap.BillingMode == "tiered_expr" {
		// Token-only image expressions must not acquire a quantity multiplier.
		if snap.EstimatedImageCount == nil {
			return nil
		}
		request := billingexpr.RequestInput{}
		if info.BillingRequestInput != nil {
			request = *info.BillingRequestInput
		}
		request.ImageCount = &count
		cost, trace, runErr := billingexpr.RunExprByHashWithRequest(snap.ExprString, snap.ExprHash, billingexpr.TokenParams{
			P: float64(snap.EstimatedPromptTokens), C: float64(snap.EstimatedCompletionTokens), Len: float64(snap.EstimatedPromptTokens),
		}, request)
		if runErr != nil {
			return types.NewErrorWithStatusCode(runErr, types.ErrorCodeModelPriceError, http.StatusBadRequest, types.ErrOptionWithSkipRetry())
		}
		// Single-track: money = USD * BillingRate; reservation scaled by the
		// pre-consume multiplier; group ratio applied after. Fail-fast on
		// saturation so oversized reservations never reach the ledger.
		usd := cost / 1_000_000
		if snap.TaskUsageBilling {
			usd = cost
		}
		moneyReserved, moneyClamp := common.MoneyFromDecimalChecked(decimal.NewFromFloat(usd).Mul(decimal.NewFromFloat(rate)))
		noteMoneyClamp(info, moneyClamp)
		if moneyClamp != nil {
			return types.NewErrorWithStatusCode(moneyClamp, types.ErrorCodeModelPriceError, http.StatusBadRequest, types.ErrOptionWithSkipRetry())
		}
		if trace.BillingUnit != billingexpr.BillingUnitRequest && snap.PreConsumeMultiplier != 0 {
			moneyReserved, moneyClamp = common.MoneyFromDecimalChecked(moneyReserved.Mul(decimal.NewFromFloat(snap.PreConsumeMultiplier)))
			noteMoneyClamp(info, moneyClamp)
			if moneyClamp != nil {
				return types.NewErrorWithStatusCode(moneyClamp, types.ErrorCodeModelPriceError, http.StatusBadRequest, types.ErrOptionWithSkipRetry())
			}
		}
		moneyAfter, moneyClamp := common.MoneyFromDecimalChecked(moneyReserved.Mul(decimal.NewFromFloat(groupRatio)))
		noteMoneyClamp(info, moneyClamp)
		if moneyClamp != nil {
			return types.NewErrorWithStatusCode(moneyClamp, types.ErrorCodeModelPriceError, http.StatusBadRequest, types.ErrOptionWithSkipRetry())
		}
		snap.EstimatedImageCount = trace.ImageCount
		snap.EstimatedMoneyBeforeGroup = moneyReserved
		snap.EstimatedMoneyAfterGroup = moneyAfter
		snap.EstimatedTier = trace.MatchedTier
		snap.EstimatedBillingUnit = trace.BillingUnit
		snap.EstimatedFixedPrice = trace.FixedPrice
		snap.GroupRatio = groupRatio
		moneyStored = moneyAfter
	} else {
		quantity := 1
		if info.PriceData.UsePrice {
			quantity = count
		}
		// Overwrite the per-attempt ratio so a failed attempt cannot leak its
		// quantity into another channel.
		info.PriceData.AddOtherRatio("n", float64(quantity))
		// Single-track: price path starts from USD (ModelPrice * Rate),
		// ratio path from the frozen base-money estimate.
		var moneyPerImage decimal.Decimal
		var moneyClamp *common.MoneyClamp
		if info.PriceData.UsePrice {
			moneyPerImage, moneyClamp = common.MoneyFromDecimalChecked(decimal.NewFromFloat(info.PriceData.ModelPrice).Mul(decimal.NewFromFloat(rate)))
		} else {
			moneyPerImage, moneyClamp = common.MoneyFromDecimalChecked(info.ImageMoneyBeforeGroup)
		}
		noteMoneyClamp(info, moneyClamp)
		if moneyClamp != nil {
			return types.NewErrorWithStatusCode(moneyClamp, types.ErrorCodeModelPriceError, http.StatusBadRequest, types.ErrOptionWithSkipRetry())
		}
		moneyGrouped, moneyClamp := common.MoneyFromDecimalChecked(moneyPerImage.Mul(decimal.NewFromFloat(groupRatio)))
		noteMoneyClamp(info, moneyClamp)
		if moneyClamp != nil {
			return types.NewErrorWithStatusCode(moneyClamp, types.ErrorCodeModelPriceError, http.StatusBadRequest, types.ErrOptionWithSkipRetry())
		}
		moneyTotal := info.PriceData.ApplyOtherRatiosToDecimal(moneyGrouped)
		moneyStored, moneyClamp = common.MoneyFromDecimalChecked(moneyTotal)
		noteMoneyClamp(info, moneyClamp)
		if moneyClamp != nil {
			return types.NewErrorWithStatusCode(moneyClamp, types.ErrorCodeModelPriceError, http.StatusBadRequest, types.ErrOptionWithSkipRetry())
		}
	}
	info.PriceData.MoneyToPreConsume = moneyStored
	info.PriceData.BillingRate = rate
	info.BillingRate = rate
	info.MoneyPreConsume = moneyStored
	if moneyStored.IsZero() && info.Billing == nil {
		return nil
	}
	info.PriceData.FreeModel = false
	if info.Billing == nil {
		return PreConsumeBilling(c, moneyStored, info)
	}
	if err := info.Billing.Reserve(moneyStored); err != nil {
		var apiErr *types.NewAPIError
		if errors.As(err, &apiErr) {
			return apiErr
		}
		return types.NewErrorWithStatusCode(err, types.ErrorCodeInsufficientUserQuota, http.StatusForbidden, types.ErrOptionWithSkipRetry())
	}
	info.FinalPreConsumedQuota = info.Billing.GetPreConsumedQuota()
	return nil
}
