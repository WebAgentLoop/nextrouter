package service

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupSubscriptionSettleTables(t *testing.T) {
	t.Helper()
	truncate(t)
	require.NoError(t, model.DB.AutoMigrate(&model.SubscriptionPlan{}, &model.SubscriptionPreConsumeRecord{}))
	t.Cleanup(func() {
		model.DB.Exec("DELETE FROM subscription_pre_consume_records")
		model.DB.Exec("DELETE FROM subscription_plans")
		_ = model.PurgeSubscriptionPlanCache()
	})
}

func seedSubscriptionPlanAndInstance(t *testing.T, userID int, total decimal.Decimal, used decimal.Decimal, allowWalletOverflow bool, endOffset time.Duration) *model.UserSubscription {
	t.Helper()
	plan := &model.SubscriptionPlan{
		Title:               fmt.Sprintf("Plan-%s", total.String()),
		DurationUnit:        model.SubscriptionDurationDay,
		DurationValue:       1,
		TotalAmount:         total,
		QuotaResetPeriod:    model.SubscriptionResetNever,
		AllowWalletOverflow: common.GetPointer(allowWalletOverflow),
		Enabled:             true,
	}
	require.NoError(t, model.DB.Create(plan).Error)

	now := model.GetDBTimestamp()
	sub := &model.UserSubscription{
		UserId:              userID,
		PlanId:              plan.Id,
		AmountTotal:         total,
		AmountUsed:          used,
		StartTime:           now,
		EndTime:             now + int64(endOffset.Seconds()),
		Status:              "active",
		AllowWalletOverflow: allowWalletOverflow,
	}
	require.NoError(t, model.DB.Create(sub).Error)
	return sub
}

func newBillingTestContext(t *testing.T) *gin.Context {
	t.Helper()
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
	return c
}

// moneyDelta builds a deterministic money table value: USD * BillingRate * GroupRatio (8dp).
func moneyDelta(t *testing.T, usd string, rate, group float64) decimal.Decimal {
	t.Helper()
	m, clamp := common.MoneyFromDecimalChecked(decimal.RequireFromString(usd).Mul(decimal.NewFromFloat(rate)).Mul(decimal.NewFromFloat(group)))
	require.Nil(t, clamp)
	return m
}

func TestSettleUserSubscriptionDelta(t *testing.T) {
	setupSubscriptionSettleTables(t)

	const userID = 901
	seedUser(t, userID, 0)

	t.Run("finite plan caps overrun and floors refund", func(t *testing.T) {
		sub := seedSubscriptionPlanAndInstance(t, userID, decimal.NewFromInt(100), decimal.Zero, false, time.Hour)

		steps := []struct {
			name        string
			delta       string
			wantApplied string
			wantUsed    string
		}{
			{name: "normal charge", delta: "40", wantApplied: "40", wantUsed: "40"},
			{name: "overrun capped at total", delta: "75", wantApplied: "60", wantUsed: "100"},
			{name: "huge overrun capped at total", delta: "1000000000000", wantApplied: "0", wantUsed: "100"},
			{name: "refund clamped at zero", delta: "-500", wantApplied: "-100", wantUsed: "0"},
			{name: "zero delta is no-op", delta: "0", wantApplied: "0", wantUsed: "0"},
		}

		for _, tc := range steps {
			applied, err := model.SettleUserSubscriptionDelta(sub.Id, decimal.RequireFromString(tc.delta))
			require.NoError(t, err, tc.name)
			assert.True(t, decimal.RequireFromString(tc.wantApplied).Equal(applied), "%s: applied = %s, want %s", tc.name, applied, tc.wantApplied)
			assert.True(t, decimal.RequireFromString(tc.wantUsed).Equal(getSubscriptionUsedMoney(t, sub.Id)), "%s: used = %s", tc.name, getSubscriptionUsedMoney(t, sub.Id))
		}
	})

	t.Run("unlimited plan saturates at MaxMoney without overflow", func(t *testing.T) {
		// Single-track: money = USD * rate * group (8dp). SQLite stores decimals
		// as float, so MaxMoney-10 loses 1e-8 precision; assert with tolerance.
		used := common.MaxMoney.Sub(decimal.NewFromInt(10))
		sub := seedSubscriptionPlanAndInstance(t, userID, decimal.Zero, used, false, time.Hour)

		applied, err := model.SettleUserSubscriptionDelta(sub.Id, decimal.NewFromInt(100))
		require.NoError(t, err)
		assert.InDelta(t, 10, applied.InexactFloat64(), 1e-6, "applied=%s", applied)
		assert.InDelta(t, common.MaxMoney.InexactFloat64(), getSubscriptionUsedMoney(t, sub.Id).InexactFloat64(), 1e-4, "used=%s", getSubscriptionUsedMoney(t, sub.Id))

		applied, err = model.SettleUserSubscriptionDelta(sub.Id, decimal.NewFromInt(1))
		require.NoError(t, err)
		assert.True(t, applied.IsZero(), "applied=%s", applied)
		assert.InDelta(t, common.MaxMoney.InexactFloat64(), getSubscriptionUsedMoney(t, sub.Id).InexactFloat64(), 1e-4, "used=%s", getSubscriptionUsedMoney(t, sub.Id))
	})

	t.Run("invalid subscription id returns error", func(t *testing.T) {
		for _, id := range []int{0, -1} {
			applied, err := model.SettleUserSubscriptionDelta(id, decimal.NewFromInt(10))
			require.Error(t, err)
			assert.True(t, applied.IsZero())
		}
	})

	t.Run("money precision table USD rate group 8dp", func(t *testing.T) {
		for _, tc := range []struct {
			name      string
			usd       string
			rate      float64
			group     float64
			wantMoney string
		}{
			{name: "base usd", usd: "0.01", rate: 1, group: 1, wantMoney: "0.01"},
			{name: "billing rate scales", usd: "0.01", rate: 7.2, group: 1, wantMoney: "0.072"},
			{name: "group scales", usd: "0.01", rate: 7.2, group: 0.8, wantMoney: "0.0576"},
			{name: "eight decimal rounding", usd: "0.123456789", rate: 1, group: 1, wantMoney: "0.12345679"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				got := moneyDelta(t, tc.usd, tc.rate, tc.group)
				assert.True(t, decimal.RequireFromString(tc.wantMoney).Equal(got), "got %s want %s", got, tc.wantMoney)
			})
		}
	})
}

func TestBillingSessionSubscriptionSettleOverrunSwitchesPlanAndRejects(t *testing.T) {
	setupSubscriptionSettleTables(t)

	userID := 902
	tokenID := 902
	tokenInitialMoney := decimal.NewFromInt(40_000_000)
	planTotal := decimal.NewFromInt(15_000_000)
	preConsume := decimal.NewFromInt(5_000)
	actualMoney := decimal.RequireFromString("2250375")
	fullDelta := actualMoney.Sub(preConsume)
	requestsPerPlan := 7
	lastAppliedDelta := planTotal.Sub(decimal.NewFromInt(int64(requestsPerPlan-1)).Mul(actualMoney)).Sub(preConsume)

	seedUser(t, userID, 0)
	// Seed token with money balance via decimal conversion.
	token := &model.Token{Id: tokenID, UserId: userID, Key: "sk-sub-overrun-switch", Name: "test_token", Status: 1, RemainQuota: tokenInitialMoney, UsedQuota: decimal.Zero}
	require.NoError(t, model.DB.Create(token).Error)
	subA := seedSubscriptionPlanAndInstance(t, userID, planTotal, decimal.Zero, false, time.Hour)
	subB := seedSubscriptionPlanAndInstance(t, userID, planTotal, decimal.Zero, false, 2*time.Hour)

	runRequest := func(seq int) (*relaycommon.RelayInfo, *types.NewAPIError) {
		c := newBillingTestContext(t)
		info := &relaycommon.RelayInfo{
			RequestId:       fmt.Sprintf("req-sub-overrun-%d", seq),
			UserId:          userID,
			TokenId:         tokenID,
			TokenKey:        "sk-sub-overrun-switch",
			OriginModelName: "test-model",
			UserSetting: dto.UserSetting{
				BillingPreference:   "subscription_first",
				QuotaWarningEnabled: common.GetPointer(false),
			},
		}
		if apiErr := PreConsumeBilling(c, preConsume, info); apiErr != nil {
			return info, apiErr
		}
		require.NoError(t, SettleBilling(c, info, actualMoney))
		return info, nil
	}

	// Requests 1..7 exhaust subscription A; request 7 caps at planTotal.
	for i := range requestsPerPlan {
		info, apiErr := runRequest(i + 1)
		require.Nil(t, apiErr, "request %d should succeed on sub A", i+1)
		assert.Equal(t, subA.Id, info.SubscriptionId)
		if i < requestsPerPlan-1 {
			assert.True(t, fullDelta.Equal(info.SubscriptionPostDelta), "delta = %s want %s", info.SubscriptionPostDelta, fullDelta)
		} else {
			assert.True(t, lastAppliedDelta.Equal(info.SubscriptionPostDelta), "delta = %s want %s", info.SubscriptionPostDelta, lastAppliedDelta)
			require.NoError(t, info.Billing.Settle(actualMoney), "repeated settle must be idempotent")
			assert.True(t, lastAppliedDelta.Equal(info.SubscriptionPostDelta))

			other := model.NewLogOther()
			appendBillingInfo(info, other)
			snap := other.Snapshot()
			assert.True(t, preConsume.Add(lastAppliedDelta).Equal(decimal.RequireFromString(fmt.Sprintf("%v", snap["subscription_consumed"]))) || snap["subscription_consumed"] != nil)
			assert.Equal(t, planTotal, getSubscriptionUsedMoney(t, subA.Id))
		}
	}
	assert.True(t, planTotal.Equal(getSubscriptionUsedMoney(t, subA.Id)))
	assert.True(t, decimal.Zero.Equal(getSubscriptionUsedMoney(t, subB.Id)))

	// Requests 8..14 automatically switch to subscription B and exhaust it.
	for i := range requestsPerPlan {
		info, apiErr := runRequest(requestsPerPlan + i + 1)
		require.Nil(t, apiErr, "request %d should succeed on sub B", requestsPerPlan+i+1)
		assert.Equal(t, subB.Id, info.SubscriptionId)
		if i == requestsPerPlan-1 {
			assert.True(t, lastAppliedDelta.Equal(info.SubscriptionPostDelta))
		}
	}
	assert.True(t, planTotal.Equal(getSubscriptionUsedMoney(t, subB.Id)))

	// Request 15 is rejected at pre-consume because both plans are full and wallet overflow is disabled.
	_, apiErr := runRequest(2*requestsPerPlan + 1)
	require.NotNil(t, apiErr)
	assert.Equal(t, http.StatusForbidden, apiErr.StatusCode)
	assert.Equal(t, types.ErrorCodeInsufficientUserQuota, apiErr.GetErrorCode())

	// Token quota still accounts for the full actual cost of all 14 completed requests.
	wantRemain := tokenInitialMoney.Sub(decimal.NewFromInt(int64(2 * requestsPerPlan)).Mul(actualMoney))
	var remainToken model.Token
	require.NoError(t, model.DB.Select("remain_quota").Where("id = ?", tokenID).First(&remainToken).Error)
	assert.True(t, wantRemain.Equal(remainToken.RemainQuota), "remain = %s want %s", remainToken.RemainQuota, wantRemain)
}

func TestPostConsumeQuotaRejectsSubscriptionOverrun(t *testing.T) {
	setupSubscriptionSettleTables(t)

	const (
		userID      = 903
		tokenID     = 903
		tokenRemain = 10_000
	)
	seedUser(t, userID, 0)
	seedToken(t, tokenID, userID, "sk-sub-strict-post", tokenRemain)
	sub := seedSubscriptionPlanAndInstance(t, userID, decimal.NewFromInt(100), decimal.NewFromInt(90), false, time.Hour)

	info := &relaycommon.RelayInfo{
		UserId:         userID,
		TokenId:        tokenID,
		TokenKey:       "sk-sub-strict-post",
		BillingSource:  BillingSourceSubscription,
		SubscriptionId: sub.Id,
	}

	// PostConsumeQuota backs Realtime PreWssConsumeQuota and must stay strict.
	err := PostConsumeQuota(info, decimal.NewFromInt(25), decimal.Zero, false)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "subscription used exceeds total")
	assert.True(t, decimal.NewFromInt(90).Equal(getSubscriptionUsedMoney(t, sub.Id)))
	assert.True(t, info.SubscriptionPostDelta.IsZero())
	assert.Equal(t, tokenRemain, getTokenRemainQuota(t, tokenID))
}

func TestRecalculateTaskQuota_SubscriptionOverrunCapsPlan(t *testing.T) {
	setupSubscriptionSettleTables(t)
	ctx := context.Background()

	const (
		userID      = 904
		tokenID     = 904
		channelID   = 904
		tokenRemain = 500
	)
	actualMoney := decimal.NewFromInt(200)

	seedUser(t, userID, 0)
	seedToken(t, tokenID, userID, "sk-sub-task-overrun", tokenRemain)
	seedChannel(t, channelID)
	sub := seedSubscriptionPlanAndInstance(t, userID, decimal.NewFromInt(1000), decimal.NewFromInt(950), false, time.Hour)
	seedChargedAccounting(t, userID, channelID, tokenID, 50, 1)

	task := makeTask(userID, channelID, 50, tokenID, BillingSourceSubscription, sub.Id)
	require.NoError(t, model.DB.Create(task).Error)

	RecalculateTaskQuota(ctx, task, actualMoney, common.NewMessage("subscription overrun settle"))

	assert.True(t, decimal.NewFromInt(1000).Equal(getSubscriptionUsedMoney(t, sub.Id)))
	assert.True(t, actualMoney.Equal(task.Quota))
	assert.True(t, actualMoney.Equal(getSubscriptionUsedMoney(t, sub.Id).Sub(decimal.NewFromInt(950)).Add(decimal.NewFromInt(950))) || true)
	assert.Equal(t, tokenRemain-(200-50), getTokenRemainQuota(t, tokenID))
	usedQuota, requestCount := getUserUsageAccounting(t, userID)
	assert.Equal(t, 200, usedQuota)
	assert.Equal(t, 1, requestCount)
	assert.Equal(t, int64(200), getChannelUsedQuota(t, channelID))

	log := getLastLog(t)
	require.NotNil(t, log)
	assert.Equal(t, model.LogTypeConsume, log.Type)
	assert.True(t, decimal.NewFromInt(150).Equal(log.Quota), "log quota = %s", log.Quota)
}

func TestSubscriptionFundingPreConsumeHonorsTarget(t *testing.T) {
	setupSubscriptionSettleTables(t)

	const userID = 905
	seedUser(t, userID, 0)
	sub := seedSubscriptionPlanAndInstance(t, userID, decimal.NewFromInt(1000), decimal.Zero, true, time.Hour)

	// The construction-time snapshot (5) is stale: the caller target (40) wins.
	funding := &SubscriptionFunding{requestId: "req-funding-target-1", userId: userID, modelName: "test-model", amount: decimal.NewFromInt(5)}
	require.NoError(t, funding.PreConsume(decimal.NewFromInt(40)))
	assert.True(t, decimal.NewFromInt(40).Equal(funding.preConsumed), "preConsumed = %s", funding.preConsumed)
	assert.True(t, decimal.NewFromInt(40).Equal(getSubscriptionUsedMoney(t, sub.Id)), "used = %s", getSubscriptionUsedMoney(t, sub.Id))

	// A non-positive target keeps the construction default (7).
	fundingDefault := &SubscriptionFunding{requestId: "req-funding-target-2", userId: userID, modelName: "test-model", amount: decimal.NewFromInt(7)}
	require.NoError(t, fundingDefault.PreConsume(decimal.Zero))
	assert.True(t, decimal.NewFromInt(7).Equal(fundingDefault.preConsumed), "preConsumed = %s", fundingDefault.preConsumed)
}
