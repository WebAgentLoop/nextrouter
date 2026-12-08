package controller

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func mustTopUpMoney(t *testing.T, s string) decimal.Decimal {
	t.Helper()
	d, err := decimal.NewFromString(s)
	require.NoError(t, err)
	return d
}

func TestTopUpMoneyFromDisplayMoneyOnly(t *testing.T) {
	savedRate := operation_setting.GetGeneralSetting().BillingRate
	operation_setting.GetGeneralSetting().BillingRate = 1
	t.Cleanup(func() { operation_setting.GetGeneralSetting().BillingRate = savedRate })

	for _, tc := range []struct {
		name    string
		display string
		want    string
		wantErr bool
	}{
		{name: "whole dollars passthrough", display: "100", want: "100"},
		{name: "cents passthrough", display: "0.01", want: "0.01"},
		{name: "8dp rounding half away", display: "0.000000005", want: "0.00000001"},
		{name: "tiny rounds down rejected", display: "0.000000004", wantErr: true},
		{name: "zero rejected", display: "0", wantErr: true},
		{name: "negative rejected", display: "-1", wantErr: true},
		{name: "max money fits", display: common.MaxMoney.String(), want: common.MaxMoney.String()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := model.TopUpMoneyFromDisplay(mustTopUpMoney(t, tc.display))
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.True(t, mustTopUpMoney(t, tc.want).Equal(got), "got %s want %s", got, tc.want)
		})
	}

	// One minor unit over the ledger bound must fail strict conversion.
	t.Run("over max money rejected", func(t *testing.T) {
		over := common.MaxMoney.Add(decimal.RequireFromString("0.00000001"))
		_, err := model.TopUpMoneyFromDisplay(over)
		require.Error(t, err)
	})
}

func TestTopUpMaxDisplayAmountMoneyOnly(t *testing.T) {
	savedRate := operation_setting.GetGeneralSetting().BillingRate
	t.Cleanup(func() { operation_setting.GetGeneralSetting().BillingRate = savedRate })

	operation_setting.GetGeneralSetting().BillingRate = 1
	maxDisplay := model.TopUpMaxDisplayAmount()
	assert.True(t, common.MaxMoney.Div(decimal.NewFromInt(1)).Truncate(0).Equal(maxDisplay), "max %s", maxDisplay)
	_, err := model.TopUpMoneyFromDisplay(maxDisplay)
	require.NoError(t, err)
	_, err = model.TopUpMoneyFromDisplay(maxDisplay.Add(decimal.NewFromInt(1)))
	require.Error(t, err)

	operation_setting.GetGeneralSetting().BillingRate = 7.2
	maxScaled := model.TopUpMaxDisplayAmount()
	assert.True(t, common.MaxMoney.Div(decimal.NewFromFloat(7.2)).Truncate(0).Equal(maxScaled), "max scaled %s", maxScaled)
	_, err = model.TopUpMoneyFromDisplay(maxScaled)
	require.NoError(t, err)
	_, err = model.TopUpMoneyFromDisplay(maxScaled.Add(decimal.NewFromInt(1)))
	require.Error(t, err)
}

func TestGetTopUpMoneyAndMaxAmountMoneyOnly(t *testing.T) {
	savedRate := operation_setting.GetGeneralSetting().BillingRate
	operation_setting.GetGeneralSetting().BillingRate = 1
	t.Cleanup(func() { operation_setting.GetGeneralSetting().BillingRate = savedRate })

	got, err := getTopUpMoney(10)
	require.NoError(t, err)
	assert.True(t, decimal.NewFromInt(10).Equal(got), "got %s", got)

	maxAmount := getMaxTopUpAmount()
	assert.Equal(t, model.TopUpMaxDisplayAmount().IntPart(), maxAmount)
	_, err = getTopUpMoney(maxAmount)
	require.NoError(t, err)
	_, err = getTopUpMoney(maxAmount + 1)
	require.Error(t, err)
}

func TestValidateTopUpMoneyMoneyOnly(t *testing.T) {
	savedRate := operation_setting.GetGeneralSetting().BillingRate
	operation_setting.GetGeneralSetting().BillingRate = 1
	t.Cleanup(func() { operation_setting.GetGeneralSetting().BillingRate = savedRate })

	maxAmount := getMaxTopUpAmount()
	money, err := validateTopUpMoney(maxAmount)
	require.NoError(t, err)
	assert.True(t, decimal.NewFromInt(maxAmount).Equal(money), "money %s", money)

	_, err = validateTopUpMoney(maxAmount + 1)
	require.EqualError(t, err, fmt.Sprintf("Top-up amount cannot exceed %d", maxAmount))

	_, err = validateTopUpMoney(0)
	require.EqualError(t, err, "Invalid top-up amount")

	_, err = validateTopUpMoney(-5)
	require.EqualError(t, err, "Invalid top-up amount")
}

func TestValidateCreditedMoneyMoneyOnly(t *testing.T) {
	half := common.MaxMoney.Div(decimal.NewFromInt(2))
	_, err := validateCreditedMoney(half)
	require.NoError(t, err)

	_, err = validateCreditedMoney(decimal.Zero)
	require.EqualError(t, err, "Top-up quota must be greater than 0")

	_, err = validateCreditedMoney(common.MaxMoney.Add(decimal.RequireFromString("0.00000001")))
	require.EqualError(t, err, "Top-up quota exceeds the range the system can represent")

	_, err = validateCreditedMoney(decimal.NewFromInt(-1))
	require.EqualError(t, err, "Top-up quota must be greater than 0")
}

func TestRequestAmountRejectsTopUpThatCannotBeSettledMoneyOnly(t *testing.T) {
	savedRate := operation_setting.GetGeneralSetting().BillingRate
	operation_setting.GetGeneralSetting().BillingRate = 1
	t.Cleanup(func() { operation_setting.GetGeneralSetting().BillingRate = savedRate })

	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	maxAmount := getMaxTopUpAmount()
	ctx.Request = httptest.NewRequest(
		http.MethodPost,
		"/api/user/amount",
		strings.NewReader(fmt.Sprintf(`{"amount":%d}`, maxAmount+1)),
	)
	ctx.Request.Header.Set("Content-Type", "application/json")

	RequestAmount(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.JSONEq(t, fmt.Sprintf(`{"message":"error","data":"Top-up amount cannot exceed %d","message_key":"Top-up amount cannot exceed {{max}}","message_params":{"max":%d}}`, maxAmount, maxAmount), recorder.Body.String())
}

func TestRequestAmountRejectsTopUpThatWouldOverflowWalletMoneyOnly(t *testing.T) {
	savedRate := operation_setting.GetGeneralSetting().BillingRate
	operation_setting.GetGeneralSetting().BillingRate = 1
	oldDB := model.DB

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.User{}))
	model.DB = db
	t.Cleanup(func() {
		operation_setting.GetGeneralSetting().BillingRate = savedRate
		model.DB = oldDB
		sqlDB, dbErr := db.DB()
		if dbErr == nil {
			require.NoError(t, sqlDB.Close())
		}
	})

	// Wallet holds MaxMoney - 0.5; crediting 1 money must exceed the ceiling.
	require.NoError(t, model.DB.Create(&model.User{
		Id:       42,
		Username: "topup_capacity_user",
		Quota:    common.MaxMoney.Sub(decimal.RequireFromString("0.5")),
		Status:   common.UserStatusEnabled,
	}).Error)

	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Set("id", 42)
	ctx.Request = httptest.NewRequest(
		http.MethodPost,
		"/api/user/amount",
		strings.NewReader(`{"amount":1}`),
	)
	ctx.Request.Header.Set("Content-Type", "application/json")

	RequestAmount(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.JSONEq(t, `{"message":"error","data":"Top-up amount limit exceeded","message_key":"Top-up amount limit exceeded"}`, recorder.Body.String())
}

func TestStripeCreditedMoneyIncludesGroupRatioMoneyOnly(t *testing.T) {
	savedRate := operation_setting.GetGeneralSetting().BillingRate
	operation_setting.GetGeneralSetting().BillingRate = 1
	oldRatio := common.TopupGroupRatio2JSONString()
	require.NoError(t, common.UpdateTopupGroupRatioByJSONString(`{"vip":2}`))
	t.Cleanup(func() {
		operation_setting.GetGeneralSetting().BillingRate = savedRate
		require.NoError(t, common.UpdateTopupGroupRatioByJSONString(oldRatio))
	})

	// vip ratio 2: 10 display credits 20 money.
	_, err := validateCreditedMoney(getStripeCreditedQuota(10, "vip"))
	require.NoError(t, err)
	assert.True(t, decimal.NewFromInt(20).Equal(getStripeCreditedQuota(10, "vip")), "vip %s", getStripeCreditedQuota(10, "vip"))

	// default ratio 1: passthrough.
	assert.True(t, decimal.NewFromInt(10).Equal(getStripeCreditedQuota(10, "default")), "default %s", getStripeCreditedQuota(10, "default"))

	// oversized display with ratio must exceed the ledger bound.
	_, err = validateCreditedMoney(getStripeCreditedQuota(model.TopUpMaxDisplayAmount().IntPart(), "vip"))
	require.Error(t, err)

	// free ratio 0 falls back to 1 in the stripe helper.
	require.NoError(t, common.UpdateTopupGroupRatioByJSONString(`{"free":0}`))
	assert.True(t, decimal.NewFromInt(1).Equal(getStripeCreditedQuota(1, "free")), "free %s", getStripeCreditedQuota(1, "free"))
}
