package common

import (
	"fmt"
	"math"

	"github.com/shopspring/decimal"
)

// Base-currency ledger math (Phase 1 foundation).
//
// The ledger records money as base-currency decimals with 8 fractional digits
// (MaxMoneyDecimals). Group ratios (GroupRatio/GroupGroupRatio) and the top-up
// ratio (TopupGroupRatio) stay pure discount coefficients outside this file:
// actual charge = base price * group ratio, credited = paid * top-up ratio.
// This file only normalizes, bounds, and audits money values so Phase 2 can
// migrate quota call sites without changing rounding or saturation policy.
//
// Negative balances remain valid within [MinMoney, MaxMoney]: billing can
// temporarily overdraw a wallet, so callers that require non-negative credits
// must apply their own positive check (same overdraft semantics as
// ValidateWalletQuota). Overflow never wraps into a credit: oversized inputs
// saturate at the bound and emit a SysError. Single-track base-money ledger;
// the legacy quota helper module has been removed, this file is the migrated implementation.

// MaxMoney/MinMoney bound every ledger value. The cap keeps the smallest unit
// (1e-8 base) far inside int64 range while leaving ample headroom for wallet
// balances; anything beyond saturates instead of wrapping.
var (
	MaxMoney = decimal.RequireFromString("999999999.99999999")
	MinMoney = MaxMoney.Neg()
)

// ValidateMoney enforces the ledger bound shared by wallet mutations.
// Negative balances within range remain valid (overdraft semantics preserved);
// callers that accept credits must apply their own positive check.
func ValidateMoney(m decimal.Decimal) error {
	if m.GreaterThan(MaxMoney) {
		return fmt.Errorf("money exceeds %s", MaxMoney.String())
	}
	if m.LessThan(MinMoney) {
		return fmt.Errorf("money below %s", MinMoney.String())
	}
	return nil
}

// MoneyClampKind identifies why a money conversion had to be saturated.
type MoneyClampKind string

// Clamp kinds reported by MoneyClamp.Kind.
const (
	MoneyClampOverflow  MoneyClampKind = "overflow"
	MoneyClampUnderflow MoneyClampKind = "underflow"
	MoneyClampNaN       MoneyClampKind = "nan"
)

// MoneyClamp describes a single saturation event: a money conversion whose
// input fell outside the ledger range (or was NaN/Inf) and was therefore
// clamped. Units are base currency (decimal strings at ledger precision).
// Single-track audit marker (quota ledger removed): capture the *Checked
// clamp and nest AuditMap() on the related log.
type MoneyClamp struct {
	Op       string         `json:"op"`       // "MoneyFromFloat" | "MoneyRound" | "MoneyFromDecimal"
	Kind     MoneyClampKind `json:"kind"`     // "overflow" | "underflow" | "nan"
	Original string         `json:"original"` // best-effort pre-clamp value in base currency ("NaN"/"+Inf"/"-Inf" for non-finite floats)
	Clamped  string         `json:"clamped"`  // the saturated result actually used, in base currency
}

// Error lets the same typed value serve both as the settlement audit marker
// and as the fail-fast error returned by strict conversions.
func (c *MoneyClamp) Error() string {
	if c == nil {
		return ""
	}
	return fmt.Sprintf("money conversion (%s) %s: original=%s, clamped=%s", c.Op, c.Kind, c.Original, c.Clamped)
}

// AuditMap renders the clamp as the marker stored for admin auditing.
// Centralized here so every future billing path records the same shape.
func (c *MoneyClamp) AuditMap() map[string]any {
	if c == nil {
		return nil
	}
	return map[string]any{
		"op":       c.Op,
		"kind":     string(c.Kind),
		"original": c.Original,
		"clamped":  c.Clamped,
	}
}

// saturateMoney clamps an already-rounded ledger value. Whenever clamping is
// triggered it logs a warning, because in normal operation a single amount
// never approaches these bounds — hitting them signals a bug or an abusive
// request. `op` names the caller. A non-nil *MoneyClamp is returned on clamp
// so callers can additionally record the event; it is nil for in-range values.
// Rounding itself is always done by the caller via decimal.Round/Truncate;
// this helper never re-implements rounding.
func saturateMoney(value decimal.Decimal, op string) (decimal.Decimal, *MoneyClamp) {
	var clamp *MoneyClamp
	switch {
	case value.GreaterThan(MaxMoney):
		clamp = &MoneyClamp{Op: op, Kind: MoneyClampOverflow, Original: value.String(), Clamped: MaxMoney.String()}
	case value.LessThan(MinMoney):
		clamp = &MoneyClamp{Op: op, Kind: MoneyClampUnderflow, Original: value.String(), Clamped: MinMoney.String()}
	default:
		return value, nil
	}
	SysError(clamp.Error())
	if clamp.Kind == MoneyClampOverflow {
		return MaxMoney, clamp
	}
	return MinMoney, clamp
}

func strictMoney(value decimal.Decimal, clamp *MoneyClamp) (decimal.Decimal, error) {
	if clamp != nil {
		return decimal.Zero, clamp
	}
	return value, nil
}

// MoneyFromFloat converts a computed money value to ledger precision,
// truncating toward zero at 8 decimals, with saturation. Use for float
// products of prices and ratios where truncation is intended.
func MoneyFromFloat(value float64) decimal.Decimal {
	money, _ := MoneyFromFloatChecked(value)
	return money
}

// MoneyFromFloatChecked is MoneyFromFloat but also returns a non-nil
// *MoneyClamp when the value was clamped, so billing callers can audit it.
func MoneyFromFloatChecked(value float64) (decimal.Decimal, *MoneyClamp) {
	const op = "MoneyFromFloat"
	switch {
	case math.IsNaN(value):
		clamp := &MoneyClamp{Op: op, Kind: MoneyClampNaN, Original: "NaN", Clamped: decimal.Zero.String()}
		SysError(clamp.Error())
		return decimal.Zero, clamp
	case math.IsInf(value, 1):
		clamp := &MoneyClamp{Op: op, Kind: MoneyClampOverflow, Original: "+Inf", Clamped: MaxMoney.String()}
		SysError(clamp.Error())
		return MaxMoney, clamp
	case math.IsInf(value, -1):
		clamp := &MoneyClamp{Op: op, Kind: MoneyClampUnderflow, Original: "-Inf", Clamped: MinMoney.String()}
		SysError(clamp.Error())
		return MinMoney, clamp
	default:
		return saturateMoney(decimal.NewFromFloat(value).Truncate(int32(MaxMoneyDecimals)), op)
	}
}

// MoneyFromFloatStrict converts an in-range value and returns a typed
// *MoneyClamp error instead of allowing a saturated result to reach billing.
func MoneyFromFloatStrict(value float64) (decimal.Decimal, error) {
	return strictMoney(MoneyFromFloatChecked(value))
}

// MoneyRound converts a float64 money value using half-away-from-zero rounding
// at 8 decimals, with saturation. Every future tiered billing path that rounds
// ledger amounts MUST use this (or MoneyFromDecimal) to avoid discrepancies.
func MoneyRound(value float64) decimal.Decimal {
	money, _ := MoneyRoundChecked(value)
	return money
}

// MoneyRoundChecked is MoneyRound but also returns a non-nil *MoneyClamp when
// the value was clamped, so billing callers can audit it.
func MoneyRoundChecked(value float64) (decimal.Decimal, *MoneyClamp) {
	const op = "MoneyRound"
	switch {
	case math.IsNaN(value):
		clamp := &MoneyClamp{Op: op, Kind: MoneyClampNaN, Original: "NaN", Clamped: decimal.Zero.String()}
		SysError(clamp.Error())
		return decimal.Zero, clamp
	case math.IsInf(value, 1):
		clamp := &MoneyClamp{Op: op, Kind: MoneyClampOverflow, Original: "+Inf", Clamped: MaxMoney.String()}
		SysError(clamp.Error())
		return MaxMoney, clamp
	case math.IsInf(value, -1):
		clamp := &MoneyClamp{Op: op, Kind: MoneyClampUnderflow, Original: "-Inf", Clamped: MinMoney.String()}
		SysError(clamp.Error())
		return MinMoney, clamp
	default:
		return saturateMoney(decimal.NewFromFloat(value).Round(int32(MaxMoneyDecimals)), op)
	}
}

// MoneyRoundStrict rounds an in-range value and returns a typed *MoneyClamp
// error instead of allowing a saturated result to reach billing.
func MoneyRoundStrict(value float64) (decimal.Decimal, error) {
	return strictMoney(MoneyRoundChecked(value))
}

// MoneyFromDecimal normalizes a computed money decimal to ledger precision
// with half-away-from-zero rounding and saturation.
func MoneyFromDecimal(d decimal.Decimal) decimal.Decimal {
	money, _ := MoneyFromDecimalChecked(d)
	return money
}

// MoneyFromDecimalChecked is MoneyFromDecimal but also returns a non-nil
// *MoneyClamp when the value was clamped, so billing callers can audit it.
func MoneyFromDecimalChecked(d decimal.Decimal) (decimal.Decimal, *MoneyClamp) {
	return saturateMoney(d.Round(int32(MaxMoneyDecimals)), "MoneyFromDecimal")
}

// MoneyFromDecimalStrict converts an in-range ledger value and rejects one
// that would otherwise saturate at the ledger boundary.
func MoneyFromDecimalStrict(d decimal.Decimal) (decimal.Decimal, error) {
	return strictMoney(MoneyFromDecimalChecked(d))
}

// Minor-unit conversion for Redis/Batch integer paths (single-track ledger).
// The ledger stores decimal(24,8); cache and batch accumulators carry int64
// minor units (money * 1e8) to keep atomic integer ops exact. 1e9 base maps
// to 1e17 minor, safely inside int64.
//
// MoneyToMinor rounds to the nearest minor unit (money is already 8dp, so
// this is exact for normalized values); MinorToMoney restores the 8dp decimal.
func MoneyToMinor(m decimal.Decimal) int64 {
	return m.Mul(decimal.NewFromInt(100000000)).Round(0).IntPart()
}

// MinorToMoney converts integer minor units back to ledger money (8dp).
func MinorToMoney(minor int64) decimal.Decimal {
	return decimal.NewFromInt(minor).Div(decimal.NewFromInt(100000000))
}

// MustMinorToMoneyStrict converts minor units and rejects out-of-ledger values.
func MustMinorToMoneyStrict(minor int64) (decimal.Decimal, error) {
	return MoneyFromDecimalStrict(MinorToMoney(minor))
}
