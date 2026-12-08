package model

import (
	"errors"
	"maps"
	"math"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/setting/operation_setting"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type TopUp struct {
	Id     int `json:"id"`
	UserId int `json:"user_id" gorm:"index"`
	// Amount is the display-unit count (Creem stores display USD here).
	// Settlement credits Amount * frozen BillingRate snapshot, except Stripe
	// which credits the stored Money directly (see creditedTopUpMoney).
	Amount decimal.Decimal `json:"amount" gorm:"type:decimal(24,8);default:0"`
	// Money is the order-time money snapshot: fiat actually charged for
	// Epay/Waffo(/Pancake)/Creem, credited base money for Stripe. Webhook
	// settlement unifies on base money via the BillingRate snapshot, never
	// the live rate.
	Money           decimal.Decimal `json:"money" gorm:"type:decimal(24,8);default:0"`
	TradeNo         string          `json:"trade_no" gorm:"unique;type:varchar(255);index"`
	PaymentMethod   string          `json:"payment_method" gorm:"type:varchar(50)"`
	PaymentProvider string          `json:"payment_provider" gorm:"type:varchar(50);default:''"`
	// BillingRate freezes the USD -> base multiplier in effect at order
	// creation (operation_setting.GetBillingRate). Webhook settlement must use
	// this snapshot, never the live rate, so a rate change between checkout
	// and callback cannot alter the credited amount. 0 marks legacy rows
	// created before the column existed; settlement falls back to the live
	// rate for those. The column is added by the existing AutoMigrate(&TopUp{})
	// in model/main.go, so fresh and old databases converge without a
	// dedicated migration. It stays out of JSON (json:"-") to keep the
	// Amount/Money response shape unchanged.
	BillingRate  float64 `json:"-" gorm:"not null;default:0"`
	CreateTime   int64   `json:"create_time"`
	CompleteTime int64   `json:"complete_time"`
	Status       string  `json:"status"`
}

const (
	PaymentMethodStripe       = "stripe"
	PaymentMethodCreem        = "creem"
	PaymentMethodWaffo        = "waffo"
	PaymentMethodWaffoPancake = "waffo_pancake"
	PaymentMethodBalance      = "balance"
)

const (
	PaymentProviderEpay         = "epay"
	PaymentProviderStripe       = "stripe"
	PaymentProviderCreem        = "creem"
	PaymentProviderWaffo        = "waffo"
	PaymentProviderWaffoPancake = "waffo_pancake"
	PaymentProviderBalance      = "balance"
)

var (
	ErrPaymentMethodMismatch = errors.New("payment method mismatch")
	ErrTopUpNotFound         = errors.New("topup not found")
	ErrTopUpStatusInvalid    = errors.New("topup status invalid")
	// These amount/balance errors reach the web console, so they carry message keys.
	// Legacy variable names keep Quota for compatibility; do not rename.
	ErrInvalidTopUpQuota        error = common.NewMessage("Invalid top-up amount")
	ErrTopUpQuotaLimitExceeded  error = common.NewMessage("Top-up amount limit exceeded")
	ErrWalletQuotaLimitExceeded error = common.NewMessage("Wallet balance limit exceeded")
)

// Single-track base-currency top-up (money only).
//
// Ledger semantics: display amounts (TopUp.Amount) are USD values; Money and
// wallet balances are base-currency decimals (8dp). Conversions use only
// BillingRate (USD -> base): money = display * BillingRate.
// Actual charge = base price * group ratio, credited = paid * top-up ratio.
// No quota-unit bridge remains.

// topUpBillingRate returns the effective USD -> base-currency multiplier.
func topUpBillingRate() float64 {
	return operation_setting.GetBillingRate()
}

// baseMoneyFromDisplayAmount converts a USD display amount to exact 8dp base
// money (money = display * BillingRate), preferring the money_math helper and
// falling back to the identical Round(8) only when the value exceeds the
// ledger bound. Callers validate the result with MoneyFromDecimalStrict, so a
// saturated fallback still fails fast instead of crediting MaxMoney.
// NOTE: this helper reads the live rate and is only correct at order-creation
// time. Settlement must use baseMoneyFromDisplayAmountWithRate with the
// frozen TopUp.BillingRate snapshot (see snapshotRateOrCurrent).
func baseMoneyFromDisplayAmount(display decimal.Decimal) decimal.Decimal {
	if money, clamp := common.MoneyFromDecimalChecked(display.Mul(decimal.NewFromFloat(topUpBillingRate()))); clamp == nil {
		return money
	}
	return display.Mul(decimal.NewFromFloat(topUpBillingRate())).Round(int32(common.MaxMoneyDecimals))
}

// baseMoneyFromDisplayAmountWithRate is the snapshot variant of
// baseMoneyFromDisplayAmount: display * explicit rate, half-away 8dp via
// common.MoneyFromDecimalChecked. A non-nil clamp means the product left the
// ledger and must fail fast at the caller (never credit a saturated value).
func baseMoneyFromDisplayAmountWithRate(display decimal.Decimal, rate float64) (decimal.Decimal, *common.MoneyClamp) {
	if math.IsNaN(rate) || math.IsInf(rate, 0) || rate <= 0 {
		rate = 1
	}
	return common.MoneyFromDecimalChecked(display.Mul(decimal.NewFromFloat(rate)))
}

// TopUpMoneyFromDisplayWithRate converts a display amount with an explicit
// rate snapshot, failing fast on saturation or non-positive results.
func TopUpMoneyFromDisplayWithRate(display decimal.Decimal, rate float64) (decimal.Decimal, error) {
	money, clamp := baseMoneyFromDisplayAmountWithRate(display, rate)
	if clamp != nil {
		return decimal.Zero, clamp
	}
	if money.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero, ErrInvalidTopUpQuota
	}
	return money, nil
}

// snapshotRateOrCurrent returns the frozen order rate, falling back to the
// live rate for legacy rows created before the BillingRate column existed.
func (topUp *TopUp) snapshotRateOrCurrent() float64 {
	if topUp != nil && !math.IsNaN(topUp.BillingRate) && !math.IsInf(topUp.BillingRate, 0) && topUp.BillingRate > 0 {
		return topUp.BillingRate
	}
	return topUpBillingRate()
}

// creditedTopUpMoney resolves the frozen credit for display-based orders
// (Epay/Waffo/WaffoPancake/Creem, plus admin补单): Amount (display) *
// snapshot BillingRate, fail-fast on saturation. Stripe orders carry a
// top-up-group ratio in Money and credit the stored Money directly instead.
func creditedTopUpMoney(topUp *TopUp) (decimal.Decimal, error) {
	if topUp == nil {
		return decimal.Zero, ErrTopUpNotFound
	}
	return TopUpMoneyFromDisplayWithRate(topUp.Amount, topUp.snapshotRateOrCurrent())
}

// TopUpMoneyFromDisplay converts a USD display amount to base money.
func TopUpMoneyFromDisplay(display decimal.Decimal) (decimal.Decimal, error) {
	money := baseMoneyFromDisplayAmount(display)
	if money.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero, ErrInvalidTopUpQuota
	}
	if _, err := common.MoneyFromDecimalStrict(money); err != nil {
		return decimal.Zero, ErrInvalidTopUpQuota
	}
	return money, nil
}

// TopUpMoneyFromDisplayRatio returns base money for a display amount carrying
// a top-up ratio (credited = paid * ratio).
func TopUpMoneyFromDisplayRatio(display decimal.Decimal, ratio float64) decimal.Decimal {
	return baseMoneyFromDisplayAmount(display.Mul(decimal.NewFromFloat(ratio)))
}

// TopUpMaxDisplayAmount returns the largest USD display amount whose base
// money still fits the ledger: floor(MaxMoney / BillingRate).
func TopUpMaxDisplayAmount() decimal.Decimal {
	rate := topUpBillingRate()
	if rate <= 0 {
		rate = 1
	}
	return common.MaxMoney.Div(decimal.NewFromFloat(rate)).Truncate(0)
}

// ValidateTopUpMoneyCapacity bounds the credited base money and checks the
// wallet ceiling so oversized top-ups are rejected before payment.
func ValidateTopUpMoneyCapacity(userId int, creditedMoney decimal.Decimal) error {
	if err := common.ValidateMoney(creditedMoney); err != nil {
		return ErrInvalidTopUpQuota
	}
	if creditedMoney.LessThanOrEqual(decimal.Zero) {
		return ErrInvalidTopUpQuota
	}
	return ValidateTopUpQuotaCapacity(userId, creditedMoney)
}

func (topUp *TopUp) Insert() error {
	// Fail-fast ledger bound on the credited Money snapshot before the row
	// exists; the value is normalized to 8dp half-away here so float dust
	// from decimal.NewFromFloat never reaches the decimal(24,8) column.
	// Amount (display/count) keeps its own controller-side bound
	// (TopUpMaxDisplayAmount), so fixtures with large Amount values still
	// insert and fail at settlement instead of here.
	money, err := common.MoneyFromDecimalStrict(topUp.Money)
	if err != nil {
		return ErrInvalidTopUpQuota
	}
	topUp.Money = money
	if math.IsNaN(topUp.BillingRate) || math.IsInf(topUp.BillingRate, 0) || topUp.BillingRate <= 0 {
		topUp.BillingRate = topUpBillingRate()
	}
	return DB.Create(topUp).Error
}

func topUpMoneyMaxCurrent(creditedMoney decimal.Decimal) (decimal.Decimal, error) {
	if creditedMoney.LessThanOrEqual(decimal.Zero) || creditedMoney.GreaterThan(common.MaxMoney) {
		return decimal.Zero, ErrInvalidTopUpQuota
	}
	return common.MaxMoney.Sub(creditedMoney), nil
}

// ValidateTopUpQuotaCapacity performs the user-facing pre-payment check. The
// settlement path repeats the same invariant with an atomic conditional
// update, because the wallet balance can change after checkout creation.
// Legacy name: Quota here means credited base money; keep the name, do not rename.
func ValidateTopUpQuotaCapacity(userId int, creditedMoney decimal.Decimal) error {
	maxCurrent, err := topUpMoneyMaxCurrent(creditedMoney)
	if err != nil {
		return err
	}

	var user User
	if err := DB.Select("quota").Where("id = ?", userId).First(&user).Error; err != nil {
		return err
	}
	if user.Quota.GreaterThan(maxCurrent) {
		return ErrTopUpQuotaLimitExceeded
	}
	return nil
}

// creditTopUpQuota atomically enforces the wallet ceiling while adding money.
// Keeping the predicate and increment in one UPDATE prevents two
// concurrent callbacks from both passing a separate read/check.
// Legacy name: Quota here means base money; keep the name, do not rename.
func creditTopUpQuota(tx *gorm.DB, userId int, creditedMoney decimal.Decimal, updates map[string]any) error {
	maxCurrent, err := topUpMoneyMaxCurrent(creditedMoney)
	if err != nil {
		return err
	}

	updateFields := make(map[string]any, len(updates)+1)
	maps.Copy(updateFields, updates)
	updateFields["quota"] = gorm.Expr("quota + ?", creditedMoney.String())

	result := tx.Model(&User{}).
		Where("id = ? AND quota <= ?", userId, maxCurrent.String()).
		Updates(updateFields)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 1 {
		return nil
	}

	var count int64
	if err := tx.Model(&User{}).Where("id = ?", userId).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return gorm.ErrRecordNotFound
	}
	return ErrTopUpQuotaLimitExceeded
}

func (topUp *TopUp) Update() error {
	var err error
	err = DB.Save(topUp).Error
	return err
}

func GetTopUpById(id int) *TopUp {
	var topUp *TopUp
	var err error
	err = DB.Where("id = ?", id).First(&topUp).Error
	if err != nil {
		return nil
	}
	return topUp
}

func GetTopUpByTradeNo(tradeNo string) *TopUp {
	var topUp *TopUp
	var err error
	err = DB.Where("trade_no = ?", tradeNo).First(&topUp).Error
	if err != nil {
		return nil
	}
	return topUp
}

func UpdatePendingTopUpStatus(tradeNo string, expectedPaymentProvider string, targetStatus string) error {
	if tradeNo == "" {
		return errors.New("payment order number not provided")
	}

	refCol := "`trade_no`"
	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		refCol = `"trade_no"`
	}

	return DB.Transaction(func(tx *gorm.DB) error {
		topUp := &TopUp{}
		if err := lockForUpdate(tx).Where(refCol+" = ?", tradeNo).First(topUp).Error; err != nil {
			return ErrTopUpNotFound
		}
		if expectedPaymentProvider != "" && topUp.PaymentProvider != expectedPaymentProvider {
			return ErrPaymentMethodMismatch
		}
		if topUp.Status != common.TopUpStatusPending {
			return ErrTopUpStatusInvalid
		}

		topUp.Status = targetStatus
		return tx.Save(topUp).Error
	})
}

// RechargeEpay 原子完成易支付订单：订单行锁、状态校验、成功更新与用户额度增加
// 在同一个事务内完成，因此同一订单的并发/重复回调（包括多实例部署下）最多充值一次。
// alreadyDone=true 表示订单此前已完成，本次为幂等重复回调。
// 进程内的 LockOrder 只是优化，正确性由本函数的数据库行锁保证。
func RechargeEpay(tradeNo string, actualPaymentMethod string, callerIp string) (alreadyDone bool, err error) {
	if tradeNo == "" {
		return false, errors.New("payment order number not provided")
	}

	refCol := "`trade_no`"
	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		refCol = `"trade_no"`
	}

	var moneyToAdd decimal.Decimal
	topUp := &TopUp{}
	err = DB.Transaction(func(tx *gorm.DB) error {
		if err := lockForUpdate(tx).Where(refCol+" = ?", tradeNo).First(topUp).Error; err != nil {
			return ErrTopUpNotFound
		}
		if topUp.PaymentProvider != PaymentProviderEpay {
			return ErrPaymentMethodMismatch
		}
		if topUp.Status == common.TopUpStatusSuccess {
			alreadyDone = true
			return nil
		}
		if topUp.Status != common.TopUpStatusPending {
			return ErrTopUpStatusInvalid
		}
		if actualPaymentMethod != "" && topUp.PaymentMethod != actualPaymentMethod {
			topUp.PaymentMethod = actualPaymentMethod
		}
		// Single-track: TopUp.Amount holds the display count, credited base
		// money = Amount * frozen BillingRate snapshot (8dp, fail-fast on
		// saturation). The order row is created at controller/topup.go
		// RequestEpay; settlement reunites with that snapshot here instead of
		// the live rate.
		credited, err := creditedTopUpMoney(topUp)
		if err != nil {
			return ErrInvalidTopUpQuota
		}
		moneyToAdd = credited
		topUp.CompleteTime = common.GetTimestamp()
		topUp.Status = common.TopUpStatusSuccess
		if err := tx.Save(topUp).Error; err != nil {
			return err
		}
		return creditTopUpQuota(tx, topUp.UserId, moneyToAdd, nil)
	})
	if err != nil {
		if !errors.Is(err, ErrTopUpNotFound) && !errors.Is(err, ErrPaymentMethodMismatch) && !errors.Is(err, ErrTopUpStatusInvalid) {
			common.SysError(common.LogText("epay topup failed: %s", err.Error()))
		}
		return false, err
	}
	if alreadyDone {
		return true, nil
	}
	syncCreditUserQuotaCache(topUp.UserId, moneyToAdd, common.LogText("epay topup"))

	common.SysLog(common.LogText("Epay top-up succeeded trade_no=%s user_id=%d money_to_add=%s money=%s", topUp.TradeNo, topUp.UserId, moneyToAdd.StringFixed(8), topUp.Money.StringFixed(8)))
	RecordTopupLog(topUp.UserId, common.NewMessage("Online top-up succeeded, amount added: {{quota}}, payment amount: {{amount}}", map[string]any{"quota": logger.FormatMoney(moneyToAdd), "amount": topUp.Money.StringFixed(8)}), callerIp, topUp.PaymentMethod, PaymentProviderEpay)
	return false, nil
}

func Recharge(referenceId string, customerId string, callerIp string) (err error) {
	if referenceId == "" {
		return errors.New("payment order number not provided")
	}

	var moneyToAdd decimal.Decimal
	topUp := &TopUp{}

	refCol := "`trade_no`"
	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		refCol = `"trade_no"`
	}

	err = DB.Transaction(func(tx *gorm.DB) error {
		err := lockForUpdate(tx).Where(refCol+" = ?", referenceId).First(topUp).Error
		if err != nil {
			return errors.New("top-up order not found")
		}

		if topUp.PaymentProvider != PaymentProviderStripe {
			return ErrPaymentMethodMismatch
		}

		if topUp.Status != common.TopUpStatusPending {
			return errors.New("invalid top-up order status")
		}

		topUp.CompleteTime = common.GetTimestamp()
		topUp.Status = common.TopUpStatusSuccess
		err = tx.Save(topUp).Error
		if err != nil {
			return err
		}

		// Single-track: TopUp.Money already stores the frozen credited base
		// money (display * top-up-group ratio * BillingRate snapshot at order
		// time, controller/topup_stripe.go RequestPay). The row is the single
		// source of truth here: unlike display-based providers, settlement
		// must not recompute from Amount because the group ratio is only
		// frozen inside Money.
		if _, err := common.MoneyFromDecimalStrict(topUp.Money); err != nil {
			return ErrInvalidTopUpQuota
		}
		if topUp.Money.LessThanOrEqual(decimal.Zero) {
			return ErrInvalidTopUpQuota
		}
		moneyToAdd = topUp.Money
		return creditTopUpQuota(tx, topUp.UserId, moneyToAdd, map[string]any{
			"stripe_customer": customerId,
		})
	})

	if err != nil {
		common.SysError(common.LogText("topup failed: %s", err.Error()))
		return errors.New("top-up failed")
	}
	syncCreditUserQuotaCache(topUp.UserId, moneyToAdd, common.LogText("stripe topup"))

	RecordTopupLog(topUp.UserId, common.NewMessage("Online top-up succeeded, amount added: {{quota}}, payment amount: {{amount}}", map[string]any{"quota": logger.FormatMoney(moneyToAdd), "amount": topUp.Amount.String()}), callerIp, topUp.PaymentMethod, PaymentMethodStripe)

	return nil
}

// topUpQueryWindowSeconds 限制充值记录查询的时间窗口（秒）。
const topUpQueryWindowSeconds int64 = 30 * 24 * 60 * 60

// topUpQueryCutoff 返回允许查询的最早 create_time（秒级 Unix 时间戳）。
func topUpQueryCutoff() int64 {
	return common.GetTimestamp() - topUpQueryWindowSeconds
}

func GetUserTopUps(userId int, pageInfo *common.PageInfo) (topups []*TopUp, total int64, err error) {
	// Start transaction
	tx := DB.Begin()
	if tx.Error != nil {
		return nil, 0, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	cutoff := topUpQueryCutoff()

	// Get total count within transaction
	err = tx.Model(&TopUp{}).Where("user_id = ? AND create_time >= ?", userId, cutoff).Count(&total).Error
	if err != nil {
		tx.Rollback()
		return nil, 0, err
	}

	// Get paginated topups within same transaction
	err = tx.Where("user_id = ? AND create_time >= ?", userId, cutoff).Order("id desc").Limit(pageInfo.GetPageSize()).Offset(pageInfo.GetStartIdx()).Find(&topups).Error
	if err != nil {
		tx.Rollback()
		return nil, 0, err
	}

	// Commit transaction
	if err = tx.Commit().Error; err != nil {
		return nil, 0, err
	}

	return topups, total, nil
}

// GetAllTopUps 获取全平台的充值记录（管理员使用，不限制时间窗口）
func GetAllTopUps(pageInfo *common.PageInfo) (topups []*TopUp, total int64, err error) {
	tx := DB.Begin()
	if tx.Error != nil {
		return nil, 0, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err = tx.Model(&TopUp{}).Count(&total).Error; err != nil {
		tx.Rollback()
		return nil, 0, err
	}

	if err = tx.Order("id desc").Limit(pageInfo.GetPageSize()).Offset(pageInfo.GetStartIdx()).Find(&topups).Error; err != nil {
		tx.Rollback()
		return nil, 0, err
	}

	if err = tx.Commit().Error; err != nil {
		return nil, 0, err
	}

	return topups, total, nil
}

// searchTopUpCountHardLimit 搜索充值记录时 COUNT 的安全上限，
// 防止对超大表执行无界 COUNT 触发 DoS。
const searchTopUpCountHardLimit = 10000

// SearchUserTopUps 按订单号搜索某用户的充值记录
func SearchUserTopUps(userId int, keyword string, pageInfo *common.PageInfo) (topups []*TopUp, total int64, err error) {
	tx := DB.Begin()
	if tx.Error != nil {
		return nil, 0, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	query := tx.Model(&TopUp{}).Where("user_id = ? AND create_time >= ?", userId, topUpQueryCutoff())
	if keyword != "" {
		pattern, perr := sanitizeLikePattern(keyword)
		if perr != nil {
			tx.Rollback()
			return nil, 0, perr
		}
		query = query.Where("trade_no LIKE ? ESCAPE '!'", pattern)
	}

	if err = query.Limit(searchTopUpCountHardLimit).Count(&total).Error; err != nil {
		tx.Rollback()
		common.SysError(common.LogText("failed to count search topups: %s", err.Error()))
		return nil, 0, common.NewMessage("Failed to search top-up records")
	}

	if err = query.Order("id desc").Limit(pageInfo.GetPageSize()).Offset(pageInfo.GetStartIdx()).Find(&topups).Error; err != nil {
		tx.Rollback()
		common.SysError(common.LogText("failed to search topups: %s", err.Error()))
		return nil, 0, common.NewMessage("Failed to search top-up records")
	}

	if err = tx.Commit().Error; err != nil {
		return nil, 0, err
	}
	return topups, total, nil
}

// SearchAllTopUps 按订单号搜索全平台充值记录（管理员使用，不限制时间窗口）
func SearchAllTopUps(keyword string, pageInfo *common.PageInfo) (topups []*TopUp, total int64, err error) {
	tx := DB.Begin()
	if tx.Error != nil {
		return nil, 0, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	query := tx.Model(&TopUp{})
	if keyword != "" {
		pattern, perr := sanitizeLikePattern(keyword)
		if perr != nil {
			tx.Rollback()
			return nil, 0, perr
		}
		query = query.Where("trade_no LIKE ? ESCAPE '!'", pattern)
	}

	if err = query.Limit(searchTopUpCountHardLimit).Count(&total).Error; err != nil {
		tx.Rollback()
		common.SysError(common.LogText("failed to count search topups: %s", err.Error()))
		return nil, 0, common.NewMessage("Failed to search top-up records")
	}

	if err = query.Order("id desc").Limit(pageInfo.GetPageSize()).Offset(pageInfo.GetStartIdx()).Find(&topups).Error; err != nil {
		tx.Rollback()
		common.SysError(common.LogText("failed to search topups: %s", err.Error()))
		return nil, 0, common.NewMessage("Failed to search top-up records")
	}

	if err = tx.Commit().Error; err != nil {
		return nil, 0, err
	}
	return topups, total, nil
}

// ManualCompleteTopUp 管理员手动完成订单并给用户充值
func ManualCompleteTopUp(tradeNo string, callerIp string) error {
	if tradeNo == "" {
		return common.NewMessage("Order number not provided")
	}

	refCol := "`trade_no`"
	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		refCol = `"trade_no"`
	}

	var userId int
	var moneyToAdd decimal.Decimal
	var payMoney decimal.Decimal
	var paymentMethod string

	err := DB.Transaction(func(tx *gorm.DB) error {
		topUp := &TopUp{}
		// 行级锁，避免并发补单
		if err := lockForUpdate(tx).Where(refCol+" = ?", tradeNo).First(topUp).Error; err != nil {
			return common.NewMessage("Top-up order does not exist")
		}

		// 幂等处理：已成功直接返回
		if topUp.Status == common.TopUpStatusSuccess {
			return nil
		}

		if topUp.Status != common.TopUpStatusPending {
			return common.NewMessage("Order is not pending payment and cannot be completed")
		}

		// Single-track: TopUp.Amount holds the display count, credited base
		// money = Amount * frozen BillingRate snapshot (8dp, fail-fast on
		// saturation). Admin补单 shares the Epay display semantics; the
		// Stripe branch below instead credits the stored Money snapshot
		// (display * top-up-group ratio * rate at order time).
		var creditedMoney decimal.Decimal
		if topUp.PaymentProvider == PaymentProviderStripe {
			creditedMoney = topUp.Money
		} else {
			frozen, cerr := creditedTopUpMoney(topUp)
			if cerr != nil {
				return ErrInvalidTopUpQuota
			}
			creditedMoney = frozen
		}
		if _, err := common.MoneyFromDecimalStrict(creditedMoney); err != nil {
			return ErrInvalidTopUpQuota
		}
		if creditedMoney.LessThanOrEqual(decimal.Zero) {
			return ErrInvalidTopUpQuota
		}
		moneyToAdd = creditedMoney

		// 标记完成
		topUp.CompleteTime = common.GetTimestamp()
		topUp.Status = common.TopUpStatusSuccess
		if err := tx.Save(topUp).Error; err != nil {
			return err
		}

		// 增加用户额度（立即写库，保持一致性）
		if err := creditTopUpQuota(tx, topUp.UserId, moneyToAdd, nil); err != nil {
			return err
		}

		userId = topUp.UserId
		payMoney = topUp.Money
		paymentMethod = topUp.PaymentMethod
		return nil
	})

	if err != nil {
		return err
	}

	// 事务外记录日志，避免阻塞
	syncCreditUserQuotaCache(userId, moneyToAdd, common.LogText("manual topup"))
	RecordTopupLog(userId, common.NewMessage("Administrator completed the order, amount added: {{quota}}, payment amount: {{amount}}", map[string]any{"quota": logger.FormatMoney(moneyToAdd), "amount": payMoney.StringFixed(8)}), callerIp, paymentMethod, "admin")
	return nil
}
func RechargeCreem(referenceId string, customerEmail string, customerName string, callerIp string) (err error) {
	if referenceId == "" {
		return errors.New("payment order number not provided")
	}

	var moneyToAdd decimal.Decimal
	topUp := &TopUp{}

	refCol := "`trade_no`"
	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		refCol = `"trade_no"`
	}

	err = DB.Transaction(func(tx *gorm.DB) error {
		err := lockForUpdate(tx).Where(refCol+" = ?", referenceId).First(topUp).Error
		if err != nil {
			return errors.New("top-up order not found")
		}

		if topUp.PaymentProvider != PaymentProviderCreem {
			return ErrPaymentMethodMismatch
		}

		if topUp.Status != common.TopUpStatusPending {
			return errors.New("invalid top-up order status")
		}

		topUp.CompleteTime = common.GetTimestamp()
		topUp.Status = common.TopUpStatusSuccess
		err = tx.Save(topUp).Error
		if err != nil {
			return err
		}

		// Single-track: TopUp.Amount holds display USD (product price) and the
		// frozen credit is Amount * BillingRate snapshot, computed at order
		// creation (controller/topup_creem.go RequestPay) and reunited here.
		// The legacy Quota/500000*Rate bridge is gone: both sides derive from
		// the same display source, so RequestPay and RechargeCreem cannot
		// drift. Product.Quota survives only as product metadata/logs.
		frozen, cerr := creditedTopUpMoney(topUp)
		if cerr != nil {
			return ErrInvalidTopUpQuota
		}
		if _, err := common.MoneyFromDecimalStrict(frozen); err != nil {
			return ErrInvalidTopUpQuota
		}
		moneyToAdd = frozen

		// 构建更新字段，优先使用邮箱，如果邮箱为空则使用用户名
		updateFields := map[string]any{}

		// 如果有客户邮箱，尝试更新用户邮箱（仅当用户邮箱为空时）
		if customerEmail != "" {
			// 先检查用户当前邮箱是否为空
			var user User
			err = tx.Where("id = ?", topUp.UserId).First(&user).Error
			if err != nil {
				return err
			}

			// 如果用户邮箱为空，则更新为支付时使用的邮箱
			if user.Email == "" {
				updateFields["email"] = customerEmail
			}
		}

		return creditTopUpQuota(tx, topUp.UserId, moneyToAdd, updateFields)
	})

	if err != nil {
		common.SysError(common.LogText("creem topup failed: %s", err.Error()))
		return errors.New("top-up failed")
	}
	syncCreditUserQuotaCache(topUp.UserId, moneyToAdd, common.LogText("creem topup"))

	RecordTopupLog(topUp.UserId, common.NewMessage("{{provider}} top-up succeeded, amount added: {{quota}}, payment amount: {{amount}}", map[string]any{"provider": "Creem", "quota": logger.FormatMoney(moneyToAdd), "amount": topUp.Money.StringFixed(2)}), callerIp, topUp.PaymentMethod, PaymentMethodCreem)

	return nil
}

func RechargeWaffo(tradeNo string, callerIp string) (err error) {
	if tradeNo == "" {
		return errors.New("payment order number not provided")
	}

	var moneyToAdd decimal.Decimal
	topUp := &TopUp{}

	refCol := "`trade_no`"
	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		refCol = `"trade_no"`
	}

	err = DB.Transaction(func(tx *gorm.DB) error {
		err := lockForUpdate(tx).Where(refCol+" = ?", tradeNo).First(topUp).Error
		if err != nil {
			return errors.New("top-up order not found")
		}

		if topUp.PaymentProvider != PaymentProviderWaffo {
			return ErrPaymentMethodMismatch
		}

		if topUp.Status == common.TopUpStatusSuccess {
			return nil // 幂等：已成功直接返回
		}

		if topUp.Status != common.TopUpStatusPending {
			return errors.New("invalid top-up order status")
		}

		// Single-track: Amount holds the display count, credited base money
		// = Amount * frozen BillingRate snapshot (8dp, fail-fast). The order
		// row is created at controller/topup_waffo.go RequestWaffoPay;
		// settlement reunites with that snapshot here.
		frozen, cerr := creditedTopUpMoney(topUp)
		if cerr != nil {
			return ErrInvalidTopUpQuota
		}
		if _, err := common.MoneyFromDecimalStrict(frozen); err != nil {
			return ErrInvalidTopUpQuota
		}
		moneyToAdd = frozen

		topUp.CompleteTime = common.GetTimestamp()
		topUp.Status = common.TopUpStatusSuccess
		if err := tx.Save(topUp).Error; err != nil {
			return err
		}

		return creditTopUpQuota(tx, topUp.UserId, moneyToAdd, nil)
	})

	if err != nil {
		common.SysError(common.LogText("waffo topup failed: %s", err.Error()))
		return errors.New("top-up failed")
	}
	syncCreditUserQuotaCache(topUp.UserId, moneyToAdd, common.LogText("waffo topup"))

	if moneyToAdd.GreaterThan(decimal.Zero) {
		RecordTopupLog(topUp.UserId, common.NewMessage("{{provider}} top-up succeeded, amount added: {{quota}}, payment amount: {{amount}}", map[string]any{"provider": "Waffo", "quota": logger.FormatMoney(moneyToAdd), "amount": topUp.Money.StringFixed(2)}), callerIp, topUp.PaymentMethod, PaymentMethodWaffo)
	}

	return nil
}

func RechargeWaffoPancake(tradeNo string) (err error) {
	if tradeNo == "" {
		return errors.New("payment order number not provided")
	}

	var moneyToAdd decimal.Decimal
	topUp := &TopUp{}

	refCol := "`trade_no`"
	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		refCol = `"trade_no"`
	}

	err = DB.Transaction(func(tx *gorm.DB) error {
		err := lockForUpdate(tx).Where(refCol+" = ?", tradeNo).First(topUp).Error
		if err != nil {
			return errors.New("top-up order not found")
		}

		if topUp.PaymentProvider != PaymentProviderWaffoPancake {
			return ErrPaymentMethodMismatch
		}

		if topUp.Status == common.TopUpStatusSuccess {
			return nil
		}

		if topUp.Status != common.TopUpStatusPending {
			return errors.New("invalid top-up order status")
		}

		// Single-track: Amount holds the display count, credited base money
		// = Amount * frozen BillingRate snapshot (8dp, fail-fast). The order
		// row is created at controller/topup_waffo_pancake.go
		// RequestWaffoPancakePay; settlement reunites with that snapshot here.
		frozen, cerr := creditedTopUpMoney(topUp)
		if cerr != nil {
			return ErrInvalidTopUpQuota
		}
		if _, err := common.MoneyFromDecimalStrict(frozen); err != nil {
			return ErrInvalidTopUpQuota
		}
		moneyToAdd = frozen

		topUp.CompleteTime = common.GetTimestamp()
		topUp.Status = common.TopUpStatusSuccess
		if err := tx.Save(topUp).Error; err != nil {
			return err
		}

		return creditTopUpQuota(tx, topUp.UserId, moneyToAdd, nil)
	})

	if err != nil {
		common.SysError(common.LogText("waffo pancake topup failed: %s", err.Error()))
		return errors.New("top-up failed")
	}
	syncCreditUserQuotaCache(topUp.UserId, moneyToAdd, common.LogText("waffo pancake topup"))

	if moneyToAdd.GreaterThan(decimal.Zero) {
		RecordLog(topUp.UserId, LogTypeTopup, common.NewMessage("{{provider}} top-up succeeded, amount added: {{quota}}, payment amount: {{amount}}", map[string]any{"provider": "Waffo Pancake", "quota": logger.FormatMoney(moneyToAdd), "amount": topUp.Money.StringFixed(2)}))
	}

	return nil
}
