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
import dayjs from '@/lib/dayjs'

import {
  formatCurrencyFromUSD,
  formatMoneyDirect,
} from './currency'

/**
 * Backend `decimal(24,8)` (shopspring) marshals with quotes, e.g. `"1.428"`,
 * so quota/money fields may arrive as strings. Coerce to a finite number:
 * strings are trimmed then `Number()`-converted; `null`/`undefined`/empty
 * strings and non-finite results (`NaN`/`Inf`) are invalid (`null`).
 */
function coerceQuotaAmount(value: unknown): number | null {
  if (value == null) return null
  if (typeof value === 'string') {
    const trimmed = value.trim()
    if (trimmed === '') return null
    const parsed = Number(trimmed)
    return Number.isFinite(parsed) ? parsed : null
  }
  if (typeof value === 'number') {
    return Number.isFinite(value) ? value : null
  }
  return null
}

// ============================================================================
// Number Formatting
// ============================================================================

export function formatNumber(
  value: number | string | null | undefined,
  locales?: Intl.LocalesArgument
): string {
  // Backend decimal compat: quoted `"1.428"` coerced above.
  const coerced = coerceQuotaAmount(value)
  if (coerced == null) return '-'
  return Intl.NumberFormat(locales, { maximumFractionDigits: 2 }).format(
    coerced
  )
}

const BYTE_UNITS = ['B', 'KB', 'MB', 'GB', 'TB']

/** A byte count in decimal units, for example 1.2 MB. */
export function formatBytes(
  bytes: number,
  locales?: Intl.LocalesArgument
): string {
  let value = bytes
  let unit = 0
  while (Math.abs(value) >= 1000 && unit < BYTE_UNITS.length - 1) {
    value /= 1000
    unit += 1
  }
  return `${Intl.NumberFormat(locales, { maximumFractionDigits: 1 }).format(value)} ${BYTE_UNITS[unit]}`
}

export function formatCompactNumber(
  value: number | string | null | undefined,
  locales?: Intl.LocalesArgument
): string {
  // Backend decimal compat: quoted `"1.428"` coerced above.
  const coerced = coerceQuotaAmount(value)
  if (coerced == null) return '-'
  return Intl.NumberFormat(locales, {
    notation: 'compact',
    maximumFractionDigits: 1,
  }).format(coerced)
}

export function formatPercent(value: number | null | undefined): string {
  if (value == null || Number.isNaN(value as number)) return '-'
  return Intl.NumberFormat(undefined, {
    style: 'percent',
    maximumFractionDigits: 2,
  }).format((value as number) / 100)
}

/**
 * @deprecated Legacy USD-only alias with no callers — do not use for base money.
 * It multiplies by BillingRate, so passing an already-converted base amount
 * double-converts. Use `formatMoneyDirect` for base money, or
 * `formatCurrencyFromUSD` for true USD amounts.
 */
export function formatCurrencyUSD(
  value: number | string | null | undefined
): string {
  return formatCurrencyFromUSD(value == null ? null : value)
}

// ============================================================================
// Quota / Money Formatting (Phase 4b: base money direct, no bridge)
// ============================================================================

/**
 * Format a balance/money pair into base-currency display.
 * Quotas are base money (`decimal(24,8)`); prefers `money`, else `quota`.
 * Backend decimal compat: both may be quoted `"1.428"` strings.
 */
export function formatQuota(
  quota: number | string | null | undefined,
  money?: number | string | null | undefined
): string {
  // Backend decimal compat: quoted `"1.428"` coerced; valid `money` wins.
  const coercedMoney = coerceQuotaAmount(money)
  if (coercedMoney != null) {
    return formatMoneyDirect(coercedMoney)
  }
  const coercedQuota = coerceQuotaAmount(quota)
  if (coercedQuota == null) return '-'
  return formatMoneyDirect(coercedQuota)
}

/**
 * Parse a base-money input back to ledger money (identity, no bridge).
 * Ledger settles in base money; inputs are already money.
 * Backend decimal compat: quoted `"1.428"` strings are coerced.
 */
export function parseQuotaFromDollars(
  amount: number | string | null | undefined
): number {
  const coerced = coerceQuotaAmount(amount)
  if (coerced == null) return 0
  return coerced
}

/**
 * Convert ledger money to the display amount (identity).
 * Reverse of parseQuotaFromDollars. `units` are base money.
 * Backend decimal compat: `units`/`money` may be quoted `"1.428"` strings.
 */
export function quotaUnitsToDollars(
  units: number | string | null | undefined,
  money?: number | string | null | undefined
): number {
  const coercedMoney = coerceQuotaAmount(money)
  if (coercedMoney != null) return coercedMoney
  const coercedUnits = coerceQuotaAmount(units)
  if (coercedUnits == null) return 0
  return coercedUnits
}

/**
 * Convert a ledger money amount to a plain number suitable for an editable input.
 * Ledger precision is decimal(24,8): preserve up to 8dp with trailing-zero trim
 * so edit fields never truncate sub-cent balances.
 * Backend decimal compat: `units`/`money` may be quoted `"1.428"` strings.
 */
export function quotaUnitsToEditableAmount(
  units: number | string | null | undefined,
  money?: number | string | null | undefined
): number {
  const amount = quotaUnitsToDollars(units, money)
  return Number(amount.toFixed(8))
}

/** Input step for the money editable field (ledger precision: 0.00000001). */
export function getEditableQuotaStep(): number {
  return 0.00000001
}

// ============================================================================
// Timestamp Formatting
// ============================================================================

/**
 * Format Unix timestamp (seconds) to YYYY-MM-DD HH:mm:ss
 */
export function formatTimestamp(timestamp: number): string {
  if (timestamp === -1) {
    return 'Never'
  }
  return formatTimestampToDate(timestamp)
}

/**
 * Format timestamp to YYYY-MM-DD HH:mm:ss
 * @param timestamp - Timestamp in seconds or milliseconds
 * @param unit - Unit of the timestamp ('seconds' or 'milliseconds')
 */
export function formatTimestampToDate(
  timestamp?: number,
  unit: 'seconds' | 'milliseconds' = 'seconds'
): string {
  if (!timestamp || timestamp === -1 || timestamp === 0) {
    return '-'
  }
  const ms = unit === 'seconds' ? timestamp * 1000 : timestamp
  return dayjs(ms).format('YYYY-MM-DD HH:mm:ss')
}

/**
 * Format timestamp as relative time, e.g. "30 seconds ago".
 * @param timestamp - Timestamp in seconds or milliseconds
 * @param unit - Unit of the timestamp ('seconds' or 'milliseconds')
 * @param locales - Locale passed to Intl.RelativeTimeFormat
 */
export function formatTimestampRelative(
  timestamp?: number,
  unit: 'seconds' | 'milliseconds' = 'seconds',
  locales?: Intl.LocalesArgument
): string {
  if (!timestamp || timestamp === -1 || timestamp === 0) {
    return '-'
  }

  const ms = unit === 'seconds' ? timestamp * 1000 : timestamp
  const diffSeconds = Math.round((ms - Date.now()) / 1000)
  const absSeconds = Math.abs(diffSeconds)
  const formatter = new Intl.RelativeTimeFormat(locales, {
    numeric: 'always',
  })

  if (absSeconds < 60) {
    return formatter.format(diffSeconds, 'second')
  }
  if (absSeconds < 3600) {
    return formatter.format(Math.round(diffSeconds / 60), 'minute')
  }
  if (absSeconds < 86400) {
    return formatter.format(Math.round(diffSeconds / 3600), 'hour')
  }
  if (absSeconds < 2592000) {
    return formatter.format(Math.round(diffSeconds / 86400), 'day')
  }
  if (absSeconds < 31536000) {
    return formatter.format(Math.round(diffSeconds / 2592000), 'month')
  }
  return formatter.format(Math.round(diffSeconds / 31536000), 'year')
}

/** Format a Date object to YYYY-MM-DD HH:mm:ss */
export function formatDateTimeStr(date: Date): string {
  return dayjs(date).format('YYYY-MM-DD HH:mm:ss')
}

/** Format a Date object to YYYY-MM-DD */
export function formatDateStr(date: Date): string {
  return dayjs(date).format('YYYY-MM-DD')
}

/** Format a Date object to HH:mm:ss */
export function formatTimeStr(date: Date): string {
  return dayjs(date).format('HH:mm:ss')
}

/**
 * Format quota/money for usage logs with ledger precision.
 * Prefers `money` when the log carries it; otherwise `quota` is money.
 * Backend decimal compat: both may be quoted `"1.428"` strings.
 */
export function formatLogQuota(
  quota: number | string | null | undefined,
  money?: number | string | null | undefined
): string {
  // Backend decimal compat: quoted `"1.428"` coerced; valid `money` wins.
  const coercedMoney = coerceQuotaAmount(money)
  if (coercedMoney != null) {
    return formatMoneyDirect(coercedMoney)
  }
  const coercedQuota = coerceQuotaAmount(quota)
  if (coercedQuota == null) return '-'
  return formatMoneyDirect(coercedQuota)
}

/**
 * Format tokens count with K/M suffixes
 */
export function formatTokens(tokens: number): string {
  if (tokens === 0) return '-'
  if (tokens < 1000) return tokens.toString()
  if (tokens < 1000000) return `${(tokens / 1000).toFixed(1)}K`
  return `${(tokens / 1000000).toFixed(2)}M`
}

/**
 * Format use time in seconds with appropriate unit
 */
export function formatUseTime(seconds: number): string {
  if (seconds < 60) return `${seconds.toFixed(1)}s`
  const minutes = Math.floor(seconds / 60)
  const remainingSeconds = seconds % 60
  return `${minutes}m ${remainingSeconds.toFixed(0)}s`
}

/**
 * Format timestamp to date input value (YYYY-MM-DDTHH:mm)
 */
export function formatTimestampForInput(timestamp: number): string {
  if (timestamp === -1) {
    return ''
  }
  return dayjs(timestamp * 1000).format('YYYY-MM-DDTHH:mm')
}

/**
 * Parse datetime-local input to Unix timestamp
 */
export function parseTimestampFromInput(value: string): number {
  if (!value) {
    return -1
  }
  const date = new Date(value)
  return Math.floor(date.getTime() / 1000)
}

// ============================================================================
// Color Generation
// ============================================================================

/**
 * Generate a consistent color from a string
 * Uses HSL for better color distribution
 */
export function stringToColor(str: string): string {
  if (!str) return 'gray'

  // Generate hash from string
  let hash = 0
  for (let i = 0; i < str.length; i++) {
    hash = str.charCodeAt(i) + ((hash << 5) - hash)
    hash = hash & hash // Convert to 32-bit integer
  }

  // Use hash to generate hue (0-360)
  const hue = Math.abs(hash % 360)

  // Use saturation and lightness that work well for tags
  const saturation = 65 + (Math.abs(hash) % 10) // 65-75%
  const lightness = 55 + (Math.abs(hash >> 8) % 10) // 55-65%

  return `hsl(${hue}, ${saturation}%, ${lightness}%)`
}
