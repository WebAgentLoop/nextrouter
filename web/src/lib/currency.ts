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
/**
 * ============================================================================
 * Currency Formatting Library (Phase 4b: base money only)
 * ============================================================================
 *
 * Ledger is single-track base money (`decimal(24,8)`). Balances, prices and
 * logs are already base money (`money = USD * BillingRate * GroupRatio`).
 * Display is `<baseCurrencySymbol><amount>` with 8dp trim; no
 * `/500000` conversion, no TOKENS/CNY/CUSTOM branches.
 *
 * Group and recharge ratios stay pure discount coefficients
 * (actual = base * group ratio, credited = paid * top-up ratio).
 */
import { toIntlLocale } from '@/i18n/languages'
import {
  useSystemConfigStore,
  DEFAULT_CURRENCY_CONFIG,
  type CurrencyConfig,
  type CurrencyDisplayType,
} from '@/stores/system-config-store'

export interface CurrencyFormatOptions {
  /** Fraction digits to use when |value| >= 1 */
  digitsLarge?: number
  /** Fraction digits to use when |value| < 1 */
  digitsSmall?: number
  /** Whether to abbreviate thousands with k suffix */
  abbreviate?: boolean
  /** Minimal absolute value to display when rounding would produce zero */
  minimumNonZero?: number
  /**
   * Use locale-aware compact notation for large values (e.g. "$28万" in zh,
   * "$280K" in en). The currency symbol is preserved.
   */
  compact?: boolean
  /** Whether to include the base currency symbol. */
  showSymbol?: boolean
  /** Locale used for number formatting (defaults to the runtime locale) */
  locale?: Intl.LocalesArgument | undefined
}

type ResolvedCurrencyFormatOptions = Omit<
  Required<CurrencyFormatOptions>,
  'locale'
> & {
  locale: Intl.LocalesArgument | undefined
}

const DEFAULT_FORMAT_OPTIONS: ResolvedCurrencyFormatOptions = {
  digitsLarge: 2,
  digitsSmall: 4,
  abbreviate: true,
  minimumNonZero: 0,
  compact: false,
  showSymbol: true,
  locale: undefined,
}

const DISPLAY_TYPE_VALUES = ['USD', 'CNY', 'TOKENS', 'CUSTOM'] as const
type DisplayTypeLiteral = (typeof DISPLAY_TYPE_VALUES)[number]

export function isCurrencyDisplayType(
  value: unknown
): value is CurrencyDisplayType {
  return (
    typeof value === 'string' &&
    DISPLAY_TYPE_VALUES.includes(value as DisplayTypeLiteral)
  )
}

export function parseCurrencyDisplayType(
  value: unknown,
  fallback: CurrencyDisplayType = 'USD'
): CurrencyDisplayType {
  return isCurrencyDisplayType(value) ? value : fallback
}

function getConfig(): CurrencyConfig {
  const { config } = useSystemConfigStore.getState()
  const currency = config?.currency ?? DEFAULT_CURRENCY_CONFIG
  const billingRate =
    typeof currency?.billingRate === 'number' &&
    Number.isFinite(currency.billingRate) &&
    currency.billingRate > 0
      ? currency.billingRate
      : DEFAULT_CURRENCY_CONFIG.billingRate
  return {
    ...DEFAULT_CURRENCY_CONFIG,
    ...currency,
    baseCurrencySymbol:
      currency?.baseCurrencySymbol?.trim() ||
      DEFAULT_CURRENCY_CONFIG.baseCurrencySymbol,
    billingRate,
  }
}

function resolveLocale(
  locale: Intl.LocalesArgument | undefined
): Intl.LocalesArgument | undefined {
  if (typeof locale === 'string') {
    return toIntlLocale(locale)
  }
  if (Array.isArray(locale)) {
    const converted = locale
      .map((item) =>
        typeof item === 'string' ? toIntlLocale(item) : undefined
      )
      .filter((item): item is string => typeof item === 'string')
    return converted.length > 0 ? converted : undefined
  }
  return locale
}

function mergeOptions(
  options?: CurrencyFormatOptions
): ResolvedCurrencyFormatOptions {
  if (!options) {
    return { ...DEFAULT_FORMAT_OPTIONS, locale: undefined }
  }
  return {
    digitsLarge: options.digitsLarge ?? DEFAULT_FORMAT_OPTIONS.digitsLarge,
    digitsSmall: options.digitsSmall ?? DEFAULT_FORMAT_OPTIONS.digitsSmall,
    abbreviate: options.abbreviate ?? DEFAULT_FORMAT_OPTIONS.abbreviate,
    minimumNonZero:
      options.minimumNonZero ?? DEFAULT_FORMAT_OPTIONS.minimumNonZero,
    compact: options.compact ?? DEFAULT_FORMAT_OPTIONS.compact,
    showSymbol: options.showSymbol ?? DEFAULT_FORMAT_OPTIONS.showSymbol,
    locale: resolveLocale(
      options.locale ?? DEFAULT_FORMAT_OPTIONS.locale
    ),
  }
}

function getFractionDigits(
  value: number,
  digitsLarge: number,
  digitsSmall: number
): number {
  return Math.abs(value) >= 1 ? digitsLarge : digitsSmall
}

/** Return the configured fraction digits for a plain currency value. */
export function getCurrencyFractionDigits(
  value: number,
  options?: CurrencyFormatOptions
): number {
  const merged = mergeOptions(options)
  return getFractionDigits(value, merged.digitsLarge, merged.digitsSmall)
}

function removeTrailingZeros(str: string): string {
  if (!str.includes('.')) return str
  return str.replace(/(\.[0-9]*?)0+$/, '$1').replace(/\.$/, '')
}

/**
 * Get the current currency configuration.
 *
 * Phase 4b returns base-money config only; legacy quota-display keys are
 * ignored. Kept as an object for call-site stability.
 */
export function getCurrencyDisplay() {
  const config = getConfig()
  return { config }
}

/**
 * Format a base-currency money amount directly with 8dp trim + symbol prefix.
 *
 * Ledger display: balances and prices are already base money
 * (`money = USD * BillingRate * GroupRatio`), so no conversion happens here.
 * The value is rounded to 8 decimals then trailing zeros are stripped
 * (`10` → `$10`, `10.10000000` → `$10.1`).
 *
 * @param amount - Base-currency amount (e.g. user `money`, `used_money`)
 * @param symbol - Display symbol; defaults to configured `baseCurrencySymbol`
 * @param options - Optional formatting (only `showSymbol`/`locale` apply)
 * @returns Symbol-prefixed trimmed amount, `-` for null/NaN
 */
export function formatMoneyDirect(
  amount: number | null | undefined,
  symbol?: string | null,
  options?: CurrencyFormatOptions
): string {
  if (amount == null || Number.isNaN(amount)) return '-'
  if (!Number.isFinite(amount)) return '-'

  const config = getConfig()
  const displaySymbol =
    typeof symbol === 'string' && symbol.trim() !== ''
      ? symbol
      : (config.baseCurrencySymbol?.trim() || '$')
  const merged = mergeOptions(options)
  if (merged.showSymbol === false) {
    return formatMoneyNumber(Math.abs(amount), merged.locale, amount < 0)
  }

  const sign = amount < 0 ? '-' : ''
  return `${sign}${displaySymbol}${formatMoneyNumber(Math.abs(amount), merged.locale, false)}`
}

function formatMoneyNumber(
  absAmount: number,
  locale: Intl.LocalesArgument | undefined,
  negative: boolean
): string {
  // Round to ledger precision (8dp) then strip trailing zeros.
  const fixed = absAmount.toFixed(8)
  const trimmed = removeTrailingZeros(fixed)
  const [intPart, decPart] = trimmed.split('.')
  let groupedInt = intPart
  try {
    groupedInt = new Intl.NumberFormat(locale, {
      useGrouping: true,
      maximumFractionDigits: 0,
    }).format(Number(intPart))
  } catch {
    groupedInt = intPart
  }
  const number = decPart ? `${groupedInt}.${decPart}` : groupedInt
  return negative ? `-${number}` : number
}

/**
 * Format a USD amount as base-currency money (`amount * BillingRate`).
 *
 * For already-computed base money prefer `formatMoneyDirect`.
 *
 * @param amountUSD - Amount in USD units (e.g. model base price in USD)
 * @param options - Optional formatting configuration
 * @returns Symbol-prefixed base money string
 */
export function formatCurrencyFromUSD(
  amountUSD: number | null | undefined,
  options?: CurrencyFormatOptions
): string {
  if (amountUSD == null || Number.isNaN(amountUSD)) return '-'

  const config = getConfig()
  const rate =
    typeof config.billingRate === 'number' &&
    Number.isFinite(config.billingRate) &&
    config.billingRate > 0
      ? config.billingRate
      : 1
  return formatMoneyDirect(amountUSD * rate, config.baseCurrencySymbol, options)
}

/**
 * Format USD amounts for billing/payment contexts.
 *
 * Phase 4b alias of `formatCurrencyFromUSD`: base money direct display.
 *
 * @param amountUSD - Amount in USD units
 * @param options - Optional formatting configuration
 * @returns Base money string
 */
export function formatBillingCurrencyFromUSD(
  amountUSD: number | null | undefined,
  options?: CurrencyFormatOptions
): string {
  if (amountUSD == null || Number.isNaN(amountUSD)) return '-'
  const config = getConfig()
  const rate =
    typeof config.billingRate === 'number' &&
    Number.isFinite(config.billingRate) &&
    config.billingRate > 0
      ? config.billingRate
      : 1
  return formatMoneyDirect(amountUSD * rate, config.baseCurrencySymbol, options)
}

/**
 * Format a quota/money pair to base-currency display.
 *
 * Phase 4b: quotas are base money (`decimal(24,8)`). Prefers the new `money`
 * field; otherwise treats `quota` as money directly with no bridge.
 *
 * @param quota - Base money value (legacy name kept for call-site stability)
 * @param options - Optional formatting configuration
 * @param money - New base money when the API provides it; wins over quota
 * @returns Base money string
 */
export function formatQuotaWithCurrency(
  quota: number | null | undefined,
  options?: CurrencyFormatOptions,
  money?: number | null | undefined
): string {
  if (
    typeof money === 'number' &&
    Number.isFinite(money)
  ) {
    return formatMoneyDirect(money, undefined, options)
  }
  if (quota == null || Number.isNaN(quota)) return '-'
  if (!Number.isFinite(quota)) return '-'

  return formatMoneyDirect(quota, undefined, options)
}

/**
 * Get the current currency label for UI display.
 *
 * Phase 4b returns the ledger base symbol (default "$").
 */
export function getCurrencyLabel(): string {
  const { config } = getCurrencyDisplay()
  return config.baseCurrencySymbol?.trim() || '$'
}

/**
 * Check if currency display is enabled.
 *
 * Phase 4b always displays base money, so this is always true.
 * Kept for call-site stability.
 */
export function isCurrencyDisplayEnabled(): boolean {
  return true
}

/**
 * Format an amount that is ALREADY in base money.
 *
 * Phase 4b alias of `formatMoneyDirect`; no exchange-rate conversion.
 *
 * @param amount - Amount already in base money
 * @param options - Optional formatting configuration
 */
export function formatLocalCurrencyAmount(
  amount: number | null | undefined,
  options?: CurrencyFormatOptions
): string {
  if (amount == null || Number.isNaN(amount)) return '-'
  return formatMoneyDirect(amount, undefined, options)
}

/**
 * Format a payment amount in a specific ISO currency (e.g. "USD", "EUR").
 *
 * Use this for gateway charge amounts whose currency is known and may differ
 * from the ledger base symbol. When `currencyCode` is omitted, falls back to
 * base-money display.
 *
 * @param amount - Charge amount already in the target currency
 * @param currencyCode - ISO 4217 code (e.g. "USD"); omit to use base display
 * @param options - Optional formatting configuration
 */
export function formatPaymentAmount(
  amount: number | null | undefined,
  currencyCode?: string,
  options?: CurrencyFormatOptions
): string {
  if (amount == null || Number.isNaN(amount)) return '-'

  if (!currencyCode) {
    return formatLocalCurrencyAmount(amount, options)
  }

  const merged = mergeOptions(options)
  const digits = Math.abs(amount) >= 1 ? merged.digitsLarge : merged.digitsSmall

  try {
    return new Intl.NumberFormat(merged.locale, {
      style: 'currency',
      currency: currencyCode,
      currencyDisplay: 'narrowSymbol',
      minimumFractionDigits: 0,
      maximumFractionDigits: merged.compact ? 1 : digits,
      notation: merged.compact ? 'compact' : 'standard',
    }).format(amount)
  } catch {
    // Invalid or unsupported currency code — fall back to a plain number
    // so the page never crashes.
    return new Intl.NumberFormat(merged.locale, {
      minimumFractionDigits: 0,
      maximumFractionDigits: digits,
    }).format(amount)
  }
}
