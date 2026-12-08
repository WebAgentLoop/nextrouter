package service

import (
	"errors"
	"time"

	"github.com/QuantumNous/new-api/model"
	"github.com/shopspring/decimal"
)

// ---------------------------------------------------------------------------
// FundingSource — 资金来源接口（钱包 or 订阅）
// ---------------------------------------------------------------------------

// FundingSource 抽象了预扣费的资金来源。
type FundingSource interface {
	// Source 返回资金来源标识："wallet" 或 "subscription"
	Source() string
	// PreConsume 从该资金来源预扣 amount 额度（本位币）
	PreConsume(amount decimal.Decimal) error
	// Settle 根据差额调整资金来源（正数补扣，负数退还）
	Settle(delta decimal.Decimal) error
	// Refund 退还所有预扣费
	Refund() error
}

// ---------------------------------------------------------------------------
// WalletFunding — 钱包资金来源实现
// ---------------------------------------------------------------------------

// ErrInsufficientWalletQuota 钱包原子预扣失败（余额不足），未发生任何扣减。
// BillingSession 据此映射为 ErrorCodeInsufficientUserQuota，
// 使 wallet_first 等计费偏好可以回退到订阅。
var ErrInsufficientWalletQuota = errors.New("wallet quota insufficient")

type WalletFunding struct {
	userId   int
	consumed decimal.Decimal // 实际预扣的用户额度（本位币）
}

func (w *WalletFunding) Source() string { return BillingSourceWallet }

func (w *WalletFunding) PreConsume(amount decimal.Decimal) error {
	if amount.LessThanOrEqual(decimal.Zero) {
		return nil
	}
	reserved, err := model.TryReserveUserQuota(w.userId, amount)
	if err != nil {
		return err
	}
	if !reserved {
		return ErrInsufficientWalletQuota
	}
	// 发送前补扣会再次预扣，累加后退款才能退回全部预扣。
	w.consumed = w.consumed.Add(amount)
	return nil
}

func (w *WalletFunding) Settle(delta decimal.Decimal) error {
	if delta.IsZero() {
		return nil
	}
	if delta.GreaterThan(decimal.Zero) {
		return model.DecreaseUserQuota(w.userId, delta, false)
	}
	return model.IncreaseUserQuota(w.userId, delta.Neg(), false)
}

func (w *WalletFunding) Refund() error {
	if w.consumed.LessThanOrEqual(decimal.Zero) {
		return nil
	}
	// IncreaseUserQuota 是 quota += N 的非幂等操作，不能重试，否则会多退额度。
	// 订阅的 RefundSubscriptionPreConsume 有 requestId 幂等保护所以可以重试。
	return model.IncreaseUserQuota(w.userId, w.consumed, false)
}

// ---------------------------------------------------------------------------
// SubscriptionFunding — 订阅资金来源实现
// ---------------------------------------------------------------------------

type SubscriptionFunding struct {
	requestId      string
	userId         int
	modelName      string
	amount         decimal.Decimal // 预扣的订阅额度（subConsume，本位币）
	subscriptionId int
	preConsumed    decimal.Decimal
	settledDelta   decimal.Decimal
	// 以下字段在 PreConsume 成功后填充，供 RelayInfo 同步使用
	AmountTotal     decimal.Decimal
	AmountUsedAfter decimal.Decimal
	PlanId          int
	PlanTitle       string
}

func (s *SubscriptionFunding) Source() string { return BillingSourceSubscription }

func (s *SubscriptionFunding) PreConsume(amount decimal.Decimal) error {
	// Honor the caller's target: BillingSession always passes the effective
	// (trust-adjusted) money, which wins over the construction-time snapshot.
	// A non-positive target keeps s.amount as the fallback default (e.g. the
	// minimal 1-minor subscription pre-consume built by NewBillingSession).
	if amount.GreaterThan(decimal.Zero) {
		s.amount = amount
	}
	res, err := model.PreConsumeUserSubscription(s.requestId, s.userId, s.modelName, 0, s.amount)
	if err != nil {
		return err
	}
	s.subscriptionId = res.UserSubscriptionId
	s.preConsumed = res.PreConsumed
	s.AmountTotal = res.AmountTotal
	s.AmountUsedAfter = res.AmountUsedAfter
	// 获取订阅计划信息
	if planInfo, err := model.GetSubscriptionPlanInfoByUserSubscriptionId(res.UserSubscriptionId); err == nil && planInfo != nil {
		s.PlanId = planInfo.PlanId
		s.PlanTitle = planInfo.PlanTitle
	}
	return nil
}

func (s *SubscriptionFunding) Settle(delta decimal.Decimal) error {
	if delta.IsZero() {
		s.settledDelta = decimal.Zero
		return nil
	}
	applied, err := model.SettleUserSubscriptionDelta(s.subscriptionId, delta)
	if err != nil {
		return err
	}
	s.settledDelta = applied
	return nil
}

func (s *SubscriptionFunding) Refund() error {
	if s.preConsumed.LessThanOrEqual(decimal.Zero) {
		return nil
	}
	return refundWithRetry(func() error {
		return model.RefundSubscriptionPreConsume(s.requestId)
	})
}

// refundWithRetry 尝试多次执行退款操作以提高成功率，只能用于基于事务的退款函数！！！！！！
// try to refund with retries, only for refund functions based on transactions!!!
func refundWithRetry(fn func() error) error {
	if fn == nil {
		return nil
	}
	const maxAttempts = 3
	var lastErr error
	for i := range maxAttempts {
		if err := fn(); err == nil {
			return nil
		} else {
			lastErr = err
		}
		if i < maxAttempts-1 {
			time.Sleep(time.Duration(200*(i+1)) * time.Millisecond)
		}
	}
	return lastErr
}
