package setting

var StripeApiSecret = ""
var StripeWebhookSecret = ""
var StripePriceId = ""

// StripeUnitPrice is the fiat/display unit price for Stripe checkout
// (per display unit), NOT base money and NOT BillingRate. Each gateway keeps
// its own unit-price scale; do not mix them or treat any UnitPrice as base.
var StripeUnitPrice = 8.0

// StripeMinTopUp is a display-unit count threshold, NOT base money.
var StripeMinTopUp = 1
var StripePromotionCodesEnabled = false
