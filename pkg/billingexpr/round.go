package billingexpr

import (
	"fmt"
	"math"
)

// QuotaRound converts a float64 quota value to int using half-away-from-zero
// rounding with int32 saturation. Retained for historical test compatibility.
// New ledger code uses base money (decimal, 8dp) and must not use this.
// Production code has no callers; do not add new callers.
func QuotaRound(f float64) int {
	quota, _ := QuotaRoundStrict(f)
	return quota
}

// QuotaRoundStrict rejects an unrepresentable pre-consume estimate.
func QuotaRoundStrict(f float64) (int, error) {
	if math.IsNaN(f) {
		return 0, fmt.Errorf("quota conversion rejected: NaN (op=QuotaRound)")
	}
	if math.IsInf(f, 1) {
		return math.MaxInt32, fmt.Errorf("quota conversion saturated: +Inf (op=QuotaRound)")
	}
	if math.IsInf(f, -1) {
		return math.MinInt32, fmt.Errorf("quota conversion saturated: -Inf (op=QuotaRound)")
	}
	r := math.Round(f)
	if r > float64(math.MaxInt32) {
		return math.MaxInt32, fmt.Errorf("quota conversion saturated: overflow (op=QuotaRound)")
	}
	if r < float64(math.MinInt32) {
		return math.MinInt32, fmt.Errorf("quota conversion saturated: underflow (op=QuotaRound)")
	}
	return int(r), nil
}
