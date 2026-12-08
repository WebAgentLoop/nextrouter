package common

import (
	"math"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 2000 money units * n=18446744073686646784 overflows the ledger cap; the
// constant below reproduces that oversized product for saturation checks.
const overflowingMoneyProduct = 2000 * 1.8446744073686647e19

// TestMoneyFromDecimalRoundsToEightDecimals guards the ledger invariant that
// every normalized amount carries at most 8 fractional digits, using
// half-away-from-zero rounding delegated to shopspring/decimal.
func TestMoneyFromDecimalRoundsToEightDecimals(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected string
	}{
		{"trims extra digits", "1.123456784", "1.12345678"},
		{"half away up", "1.123456785", "1.12345679"},
		{"rounds up", "1.123456786", "1.12345679"},
		{"negative half away", "-1.123456785", "-1.12345679"},
		{"keeps short scale", "1.5", "1.5"},
		{"tiny rounds down", "0.000000004", "0"},
		{"tiny half up", "0.000000005", "0.00000001"},
		{"negative tiny half away", "-0.000000005", "-0.00000001"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := MoneyFromDecimal(decimal.RequireFromString(tc.input))
			assert.True(t, got.Equal(decimal.RequireFromString(tc.expected)), "input %s: got %s, want %s", tc.input, got.String(), tc.expected)
		})
	}
}

// TestMoneyFromFloatTruncatesToEightDecimals guards the truncating entry point:
// extra digits are dropped toward zero, never rounded.
func TestMoneyFromFloatTruncatesToEightDecimals(t *testing.T) {
	assert.True(t, MoneyFromFloat(1.5).Equal(decimal.RequireFromString("1.5")))
	assert.True(t, MoneyFromFloat(1.123456789).Equal(decimal.RequireFromString("1.12345678")), "got %s", MoneyFromFloat(1.123456789).String())
	assert.True(t, MoneyFromFloat(-1.123456789).Equal(decimal.RequireFromString("-1.12345678")), "got %s", MoneyFromFloat(-1.123456789).String())
}

// TestMoneyRoundHalfAwayFromZero checks the rounding float entry point.
// Values already at ledger precision pass through; values just below/above
// the 9th-decimal half boundary round deterministically (kept 1e-9 away from
// the boundary so binary representation cannot flip the result).
func TestMoneyRoundHalfAwayFromZero(t *testing.T) {
	assert.True(t, MoneyRound(2.5).Equal(decimal.NewFromInt(2).Add(decimal.NewFromFloat(0.5))), "got %s", MoneyRound(2.5).String())
	assert.True(t, MoneyRound(-2.5).Equal(decimal.NewFromInt(-2).Add(decimal.NewFromFloat(-0.5))), "got %s", MoneyRound(-2.5).String())
	assert.True(t, MoneyRound(1.000000004).Equal(decimal.NewFromInt(1)), "got %s", MoneyRound(1.000000004).String())
	assert.True(t, MoneyRound(1.000000006).Equal(decimal.RequireFromString("1.00000001")), "got %s", MoneyRound(1.000000006).String())
	assert.True(t, MoneyRound(0.000000006).Equal(decimal.RequireFromString("0.00000001")), "got %s", MoneyRound(0.000000006).String())
}

// TestMoneyOverflowSaturates guards the billing safety invariant that
// oversized money products saturate instead of wrapping into a credit.
func TestMoneyOverflowSaturates(t *testing.T) {
	assert.True(t, MoneyFromFloat(overflowingMoneyProduct).Equal(MaxMoney))
	assert.True(t, MoneyFromFloat(-overflowingMoneyProduct).Equal(MinMoney))
	assert.True(t, MoneyFromFloat(math.Inf(1)).Equal(MaxMoney))
	assert.True(t, MoneyFromFloat(math.Inf(-1)).Equal(MinMoney))
	assert.True(t, MoneyFromFloat(math.NaN()).Equal(decimal.Zero))
	assert.True(t, MoneyRound(overflowingMoneyProduct).Equal(MaxMoney))
	assert.True(t, MoneyRound(math.NaN()).Equal(decimal.Zero))
	assert.True(t, MoneyFromDecimal(decimal.NewFromInt(2000).Mul(decimal.NewFromFloat(1.8446744073686647e19))).Equal(MaxMoney))
	assert.True(t, MoneyFromDecimal(decimal.NewFromInt(-2000).Mul(decimal.NewFromFloat(1.8446744073686647e19))).Equal(MinMoney))
}

// TestMoneyFromFloatChecked verifies the clamp descriptor is nil in range and
// carries the correct kind/clamped value on saturation, so future billing
// callers can audit the event.
func TestMoneyFromFloatChecked(t *testing.T) {
	money, clamp := MoneyFromFloatChecked(42.9)
	assert.True(t, money.Equal(decimal.NewFromFloat(42.9).Truncate(int32(MaxMoneyDecimals))))
	assert.Nil(t, clamp)

	money, clamp = MoneyFromFloatChecked(overflowingMoneyProduct)
	assert.True(t, money.Equal(MaxMoney))
	if assert.NotNil(t, clamp) {
		assert.Equal(t, "MoneyFromFloat", clamp.Op)
		assert.Equal(t, MoneyClampOverflow, clamp.Kind)
		assert.Equal(t, MaxMoney.String(), clamp.Clamped)
	}

	money, clamp = MoneyFromFloatChecked(-overflowingMoneyProduct)
	assert.True(t, money.Equal(MinMoney))
	if assert.NotNil(t, clamp) {
		assert.Equal(t, MoneyClampUnderflow, clamp.Kind)
		assert.Equal(t, MinMoney.String(), clamp.Clamped)
	}

	money, clamp = MoneyFromFloatChecked(math.NaN())
	assert.True(t, money.Equal(decimal.Zero))
	if assert.NotNil(t, clamp) {
		assert.Equal(t, MoneyClampNaN, clamp.Kind)
		assert.Equal(t, decimal.Zero.String(), clamp.Clamped)
	}

	money, clamp = MoneyFromFloatChecked(math.Inf(1))
	assert.True(t, money.Equal(MaxMoney))
	if assert.NotNil(t, clamp) {
		assert.Equal(t, MoneyClampOverflow, clamp.Kind)
	}

	// Audit shape stays stable for future log attachment.
	_, clamp = MoneyFromFloatChecked(overflowingMoneyProduct)
	require.NotNil(t, clamp)
	audit := clamp.AuditMap()
	assert.Equal(t, "MoneyFromFloat", audit["op"])
	assert.Equal(t, "overflow", audit["kind"])
	assert.Equal(t, MaxMoney.String(), audit["clamped"])
	assert.Contains(t, clamp.Error(), "MoneyFromFloat")
}

// TestMoneyFromFloatStrictReturnsTypedClampError verifies the fail-fast
// variant returns the clamp itself as a typed error.
func TestMoneyFromFloatStrictReturnsTypedClampError(t *testing.T) {
	money, err := MoneyFromFloatStrict(42.9)
	require.NoError(t, err)
	assert.True(t, money.Equal(decimal.NewFromFloat(42.9).Truncate(int32(MaxMoneyDecimals))))

	money, err = MoneyFromFloatStrict(overflowingMoneyProduct)
	assert.True(t, money.Equal(decimal.Zero))
	var clamp *MoneyClamp
	require.ErrorAs(t, err, &clamp)
	assert.Equal(t, MoneyClampOverflow, clamp.Kind)
	assert.Equal(t, MaxMoney.String(), clamp.Clamped)
	assert.ErrorContains(t, err, "MoneyFromFloat")
	assert.ErrorContains(t, err, "overflow")
}

// TestMoneyRoundChecked verifies the rounding entry point reports clamps the
// same way.
func TestMoneyRoundChecked(t *testing.T) {
	money, clamp := MoneyRoundChecked(2.5)
	assert.True(t, money.Equal(decimal.NewFromFloat(2.5)))
	assert.Nil(t, clamp)

	money, clamp = MoneyRoundChecked(overflowingMoneyProduct)
	assert.True(t, money.Equal(MaxMoney))
	if assert.NotNil(t, clamp) {
		assert.Equal(t, "MoneyRound", clamp.Op)
		assert.Equal(t, MoneyClampOverflow, clamp.Kind)
	}

	_, err := MoneyRoundStrict(overflowingMoneyProduct)
	var strictClamp *MoneyClamp
	require.ErrorAs(t, err, &strictClamp)
	assert.Equal(t, "MoneyRound", strictClamp.Op)
}

// TestMoneyFromDecimalChecked verifies the decimal entry point reports clamps.
func TestMoneyFromDecimalChecked(t *testing.T) {
	money, clamp := MoneyFromDecimalChecked(decimal.RequireFromString("41.716666665"))
	assert.True(t, money.Equal(decimal.RequireFromString("41.71666667")))
	assert.Nil(t, clamp)

	money, clamp = MoneyFromDecimalChecked(decimal.NewFromInt(2000).Mul(decimal.NewFromFloat(1.8446744073686647e19)))
	assert.True(t, money.Equal(MaxMoney))
	if assert.NotNil(t, clamp) {
		assert.Equal(t, "MoneyFromDecimal", clamp.Op)
		assert.Equal(t, MoneyClampOverflow, clamp.Kind)
	}

	money, err := MoneyFromDecimalStrict(decimal.RequireFromString("1.5"))
	require.NoError(t, err)
	assert.True(t, money.Equal(decimal.RequireFromString("1.5")))
}

// TestValidateMoney verifies the ledger bound accepts overdraft within range
// and rejects amounts beyond either bound.
func TestValidateMoney(t *testing.T) {
	require.NoError(t, ValidateMoney(decimal.Zero))
	require.NoError(t, ValidateMoney(decimal.RequireFromString("-5.5")))
	require.NoError(t, ValidateMoney(MaxMoney))
	require.NoError(t, ValidateMoney(MinMoney))
	require.Error(t, ValidateMoney(MaxMoney.Add(decimal.RequireFromString("0.00000001"))))
	require.Error(t, ValidateMoney(MinMoney.Sub(decimal.RequireFromString("0.00000001"))))
}
