package setting

// Waffo Pancake hosted checkout configuration. Gateway is enabled once
// MerchantID + PrivateKey + ProductID are populated (no separate Enabled
// flag, matching Stripe / Creem). StoreID + ProductID are operator-bound
// via SaveWaffoPancakeConfig.
var (
	WaffoPancakeMerchantID string
	WaffoPancakePrivateKey string
	WaffoPancakeReturnURL  string
	// WaffoPancakeUnitPrice is the fiat/display unit price (per display unit),
	// NOT base money and NOT BillingRate. Each gateway keeps its own
	// unit-price scale; do not mix them or treat any UnitPrice as base.
	WaffoPancakeUnitPrice float64 = 1.0
	// WaffoPancakeMinTopUp is a display-unit count threshold, NOT base money.
	WaffoPancakeMinTopUp  int = 1
	WaffoPancakeStoreID   string
	WaffoPancakeProductID string
	// WaffoPancakeCurrency is the ISO 4217 code that the Pancake
	// store charges in (e.g. "USD", "EUR"). Defaults to "USD". The frontend
	// uses this to label the payment amount shown to the user; settlement
	// still credits base money via Amount * BillingRate snapshot.
	WaffoPancakeCurrency string = "USD"
)
