package service

import (
	"math"
	"net/http"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/relaykit/types"
	hosttypes "github.com/QuantumNous/new-api/types"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

// TestAttachMoneySaturationNestsUnderAdminInfo verifies the money saturation
// marker is nested under other.admin_info.money_saturation (admin-only).
func TestAttachQuotaSaturationNestsUnderAdminInfo(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx, _ := gin.CreateTestContext(nil)

	relayInfo := &relaycommon.RelayInfo{
		UserId:          7,
		OriginModelName: "gpt-image-1",
		MoneyClamp: &common.MoneyClamp{
			Op:       "MoneyFromDecimal",
			Kind:     common.MoneyClampOverflow,
			Original: "18000000000000000000",
			Clamped:  common.MaxMoney.String(),
		},
	}

	other := model.NewLogOther()
	other.SetPublic("model_price", 0.004)
	attachMoneySaturation(ctx, relayInfo, other)

	adminInfo, ok := other.Snapshot()["admin_info"].(map[string]any)
	require.True(t, ok, "admin_info should be created")
	sat, ok := adminInfo["money_saturation"].(map[string]any)
	require.True(t, ok, "money_saturation should be nested under admin_info")
	require.Equal(t, "MoneyFromDecimal", sat["op"])
	require.Equal(t, string(common.MoneyClampOverflow), sat["kind"])
}

func TestCalcViolationFeeQuotaSaturates(t *testing.T) {
	// Single-track: base money = amount(base)*groupRatio, no BillingRate.
	// An oversized fee fails closed (returns Zero, never a saturated
	// MaxMoney) so it is never charged.
	m := calcViolationFeeMoney(1e20, 1)
	require.True(t, m.IsZero(), "oversized fee must not be charged, got %s", m)
	// Ordinary fees still convert half-away 8dp: 0.05 base * 7.2 group = 0.36.
	m = calcViolationFeeMoney(0.05, 7.2)
	require.True(t, decimal.RequireFromString("0.36").Equal(m), "fee = %s", m)
}

func TestCalcOpenRouterCacheCreateTokensDoesNotWrap(t *testing.T) {
	got := CalcOpenRouterCacheCreateTokens(dto.Usage{Cost: math.Inf(1)}, hosttypes.PriceData{
		ModelRatio:         1,
		CacheCreationRatio: 2,
		CacheRatio:         1,
		CompletionRatio:    1,
	})
	require.Equal(t, -1, got)
}

// TestAttachMoneySaturationPreservesExistingAdminInfo verifies the marker is
// merged into a pre-existing admin_info map without clobbering it.
func TestAttachQuotaSaturationPreservesExistingAdminInfo(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx, _ := gin.CreateTestContext(nil)

	relayInfo := &relaycommon.RelayInfo{
		MoneyClamp: &common.MoneyClamp{Op: "MoneyFromDecimal", Kind: common.MoneyClampUnderflow, Clamped: common.MinMoney.String()},
	}
	other := model.NewLogOther()
	other.SetAdmin("admin_username", "root")
	attachMoneySaturation(ctx, relayInfo, other)

	adminInfo := other.Snapshot()["admin_info"].(map[string]any)
	require.Equal(t, "root", adminInfo["admin_username"], "existing admin_info fields preserved")
	require.NotNil(t, adminInfo["money_saturation"])
}

// TestAttachMoneySaturationNoClampNoMarker verifies the common case (no
// saturation) leaves the log untouched.
func TestAttachQuotaSaturationNoClampNoMarker(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx, _ := gin.CreateTestContext(nil)

	relayInfo := &relaycommon.RelayInfo{MoneyClamp: nil}
	other := model.NewLogOther()
	other.SetPublic("model_price", 0.004)
	attachMoneySaturation(ctx, relayInfo, other)

	_, hasAdmin := other.Snapshot()["admin_info"]
	require.False(t, hasAdmin, "no admin_info should be added when there is no clamp")
}

func TestPreConsumeBillingRejectsSaturatedQuotaBeforeDeduction(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(nil)
	info := &relaycommon.RelayInfo{
		MoneyClamp: &common.MoneyClamp{
			Op:       "MoneyFromDecimal",
			Kind:     common.MoneyClampOverflow,
			Original: "1000000000000000019884624838656",
			Clamped:  common.MaxMoney.String(),
		},
	}

	apiErr := PreConsumeBilling(c, common.MaxMoney, info)

	require.NotNil(t, apiErr)
	require.Equal(t, types.ErrorCodeModelPriceError, apiErr.GetErrorCode())
	require.Equal(t, http.StatusBadRequest, apiErr.StatusCode)
	require.Same(t, info.MoneyClamp, apiErr.Err)
	var clamp *common.MoneyClamp
	require.ErrorAs(t, apiErr, &clamp)
	require.Same(t, info.MoneyClamp, clamp)
	require.Nil(t, info.Billing)
}

func TestPreConsumeBillingRejectsNegativeQuotaBeforeDeduction(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(nil)
	info := &relaycommon.RelayInfo{}

	apiErr := PreConsumeBilling(c, decimal.NewFromInt(-1), info)

	require.NotNil(t, apiErr)
	require.Equal(t, types.ErrorCodeModelPriceError, apiErr.GetErrorCode())
	require.Equal(t, http.StatusBadRequest, apiErr.StatusCode)
	require.Nil(t, info.Billing)
}
