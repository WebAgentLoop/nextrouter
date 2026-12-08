package controller

import (
	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

func GetSubscription(c *gin.Context) {
	var remainMoney decimal.Decimal
	var usedMoney decimal.Decimal
	var err error
	var token *model.Token
	var expiredTime int64
	if common.DisplayTokenStatEnabled {
		tokenId := c.GetInt("token_id")
		token, err = model.GetTokenById(tokenId)
		if err == nil && token != nil {
			expiredTime = token.ExpiredTime
			remainMoney = token.RemainQuota
			usedMoney = token.UsedQuota
		}
	} else {
		userId := c.GetInt("id")
		remainMoney, err = model.GetUserQuota(userId, false)
		if err == nil {
			usedMoney, err = model.GetUserUsedQuota(userId)
		}
	}
	if expiredTime <= 0 {
		expiredTime = 0
	}
	if err != nil {
		openAIError := types.OpenAIError{
			Message: err.Error(),
			Type:    "upstream_error",
		}
		c.JSON(200, gin.H{
			"error": openAIError,
		})
		return
	}
	// Single-track ledger: base money only (8dp).
	totalMoney := remainMoney.Add(usedMoney)
	if token != nil && token.UnlimitedQuota {
		totalMoney = decimal.NewFromInt(100000000)
	}
	baseAmount := totalMoney.InexactFloat64()
	// OpenAI compat: field names keep the legacy "USD" suffix, but values are
	// converted from base money via BillingRate (USD = base / rate).
	usdMoney, _ := common.MoneyFromDecimalChecked(totalMoney.Div(decimal.NewFromFloat(operation_setting.GetBillingRate())))
	usdAmount := usdMoney.InexactFloat64()
	subscription := OpenAISubscriptionResponse{
		Object:               "billing_subscription",
		HasPaymentMethod:     true,
		SoftLimitUSD:         usdAmount,
		HardLimitUSD:         usdAmount,
		SystemHardLimitUSD:   usdAmount,
		AccessUntil:          expiredTime,
		SoftLimitMoney:       baseAmount,
		HardLimitMoney:       baseAmount,
		SystemHardLimitMoney: baseAmount,
		BaseCurrencySymbol:   operation_setting.GetBaseCurrencySymbol(),
		BillingRate:          operation_setting.GetBillingRate(),
	}
	c.JSON(200, subscription)
	return
}

func GetUsage(c *gin.Context) {
	var usedMoney decimal.Decimal
	var err error
	var token *model.Token
	if common.DisplayTokenStatEnabled {
		tokenId := c.GetInt("token_id")
		token, err = model.GetTokenById(tokenId)
		if err == nil && token != nil {
			usedMoney = token.UsedQuota
		}
	} else {
		userId := c.GetInt("id")
		usedMoney, err = model.GetUserUsedQuota(userId)
	}
	if err != nil {
		openAIError := types.OpenAIError{
			Message: err.Error(),
			Type:    "new_api_error",
		}
		c.JSON(200, gin.H{
			"error": openAIError,
		})
		return
	}
	// Single-track ledger: base money only (8dp).
	amount := usedMoney.InexactFloat64()
	usage := OpenAIUsageResponse{
		Object:             "list",
		TotalUsage:         amount * 100,
		TotalUsageMoney:    usedMoney.Mul(decimal.NewFromInt(100)).InexactFloat64(),
		BaseCurrencySymbol: operation_setting.GetBaseCurrencySymbol(),
		BillingRate:        operation_setting.GetBillingRate(),
	}
	c.JSON(200, usage)
	return
}
