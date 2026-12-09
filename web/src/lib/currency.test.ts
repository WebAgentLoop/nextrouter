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
import assert from 'node:assert/strict'
import { afterEach, describe, test } from 'vitest'

import {
  formatCurrencyFromUSD,
  formatMoneyDirect,
  formatPaymentAmount,
  formatQuotaWithCurrency,
} from './currency'
import { useSystemConfigStore } from '../stores/system-config-store'

function setCurrencyConfig(
  overrides: Record<string, number | string> = {}
): void {
  useSystemConfigStore.setState({
    config: {
      systemName: 'Test',
      logo: '',
      currency: {
        baseCurrencySymbol: '$',
        ...overrides,
      },
    },
  })
}

afterEach(() => {
  setCurrencyConfig({
    baseCurrencySymbol: '$',
  })
})

describe('formatMoneyDirect', () => {
  test('trims to 8dp with symbol prefix', () => {
    setCurrencyConfig({ baseCurrencySymbol: '$' })
    assert.equal(formatMoneyDirect(10, '$'), '$10')
    assert.equal(formatMoneyDirect(10.1, '$'), '$10.1')
    assert.equal(formatMoneyDirect(10.123456789, '$'), '$10.12345679')
    assert.equal(formatMoneyDirect(0, '$'), '$0')
  })

  test('uses configured base symbol by default', () => {
    setCurrencyConfig({ baseCurrencySymbol: '¥' })
    assert.ok(formatMoneyDirect(5).includes('¥'))
  })

  test('returns dash for null/NaN', () => {
    assert.equal(formatMoneyDirect(null), '-')
    assert.equal(formatMoneyDirect(Number.NaN), '-')
  })
})

describe('formatCurrencyFromUSD', () => {
  test('base direct: amount with base symbol (no conversion)', () => {
    setCurrencyConfig({
      baseCurrencySymbol: '€',
    })
    const result = formatCurrencyFromUSD(10)
    assert.ok(result.includes('10'))
    assert.ok(result.includes('€'))
  })

  test('returns dash for null', () => {
    assert.equal(formatCurrencyFromUSD(null), '-')
  })
})

describe('formatQuotaWithCurrency', () => {
  test('prefers money over quota', () => {
    setCurrencyConfig({ baseCurrencySymbol: '$' })
    assert.equal(formatQuotaWithCurrency(999, undefined, 10), '$10')
  })

  test('treats quota as base money directly', () => {
    setCurrencyConfig({ baseCurrencySymbol: '$' })
    assert.equal(formatQuotaWithCurrency(10), '$10')
  })
})

describe('formatPaymentAmount fallback', () => {
  test('valid ISO code works', () => {
    const result = formatPaymentAmount(10, 'USD')
    assert.ok(result.includes('10'))
  })

  test('invalid code USDT does not throw', () => {
    assert.doesNotThrow(() => formatPaymentAmount(10, 'USDT'))
    const result = formatPaymentAmount(10, 'USDT')
    assert.ok(result.includes('10'))
  })

  test('unknown code ZZZ does not throw', () => {
    assert.doesNotThrow(() => formatPaymentAmount(10, 'ZZZ'))
  })
})
