/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import type { TFunction } from 'i18next'

import { formatMoneyDirect, formatPaymentAmount } from '@/lib/currency'

import { DEFAULT_DISCOUNT_RATE } from '../constants'

// ============================================================================
// Wallet-specific Formatting Functions
// ============================================================================

/**
 * Format a Creem product price in its gateway currency (USD/EUR).
 * Converges to `formatPaymentAmount` so ISO currency display stays in one place.
 */
export function formatCreemPrice(
  price: number,
  currency: 'USD' | 'EUR'
): string {
  return formatPaymentAmount(price, currency)
}

/**
 * Format large quota numbers with K/M suffix
 */
export function formatQuotaShort(quota: number): string {
  if (quota >= 1000000) {
    return `${(quota / 1000000).toFixed(1)}M`
  }
  if (quota >= 1000) {
    return `${(quota / 1000).toFixed(1)}K`
  }
  return quota.toString()
}

/**
 * Format a base-money amount for wallet display.
 * Converges to `formatMoneyDirect` (8dp trim + base symbol); amounts here are
 * already base money, so no exchange-rate conversion happens.
 */
export function formatCurrency(amount: number | string): string {
  const numeric =
    typeof amount === 'number' ? amount : Number.parseFloat(String(amount))
  if (!Number.isFinite(numeric)) return '-'

  return formatMoneyDirect(numeric)
}

/**
 * Get discount label for display (e.g., "20% OFF")
 */
export function getDiscountLabel(discount: number, t: TFunction): string {
  if (discount >= DEFAULT_DISCOUNT_RATE) {
    return ''
  }
  const off = Math.round((1 - discount) * 100)
  return t('{{percent}}% OFF', { percent: off })
}

/**
 * Calculate pricing details for a preset amount.
 *
 * Ledger is single-track base money: preset, price and discount are all base
 * money multipliers, so no currency conversion happens here.
 *
 * @deprecated `usdExchangeRate` is ignored (kept only for call-site stability).
 * Pass `presetValue`, `priceRatio` and `discount`; base money needs no rate.
 */
export function calculatePresetPricing(
  presetValue: number,
  priceRatio: number,
  discount: number,
  /** @deprecated Ignored; base money needs no exchange rate. */
  usdExchangeRate: number = 1
) {
  void usdExchangeRate
  const originalPrice = presetValue * priceRatio
  const actualPrice = originalPrice * discount
  const savedAmount = originalPrice - actualPrice
  const hasDiscount = discount < 1.0
  // Base money direct: the preset itself is the display amount.
  const displayValue = presetValue

  return {
    displayValue,
    originalPrice,
    actualPrice,
    savedAmount,
    hasDiscount,
  }
}
