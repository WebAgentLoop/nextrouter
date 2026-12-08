package common

import (
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

// BillingSettler 抽象计费会话的生命周期操作。
// 由 service.BillingSession 实现，存储在 RelayInfo 上以避免循环引用。
type BillingSettler interface {
	// Settle 根据实际消耗本位币进行结算，计算 delta = actualMoney - preConsumedMoney，
	// 同时调整资金来源（钱包/订阅）和令牌额度。
	Settle(actualMoney decimal.Decimal) error

	// Refund 退还所有预扣费额度（资金来源 + 令牌），幂等安全。
	// 通过 gopool 异步执行。如果已经结算或退款则不做任何操作。
	Refund(c *gin.Context)

	// NeedsRefund 返回会话是否存在需要退还的预扣状态（未结算且未退款）。
	NeedsRefund() bool

	// GetPreConsumedQuota 返回实际预扣的本位币（信任用户可能为 0）。
	GetPreConsumedQuota() decimal.Decimal

	// Reserve 将预扣额度补到目标值；若目标值不高于当前预扣额度则不做任何事。
	Reserve(targetMoney decimal.Decimal) error

	// ReserveBeforeSubmit 与 Reserve 相同，用于发起上游请求前价格已经确定的补扣
	// （例如任务重试换到更贵的渠道）：钱包余额不足时返回额度不足，不记为欠费。
	ReserveBeforeSubmit(targetMoney decimal.Decimal) error
}
