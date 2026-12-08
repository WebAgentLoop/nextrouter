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
import { zodResolver } from '@hookform/resolvers/zod'
import type { Resolver } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'

import { FormDirtyIndicator } from '../components/form-dirty-indicator'
import { FormNavigationGuard } from '../components/form-navigation-guard'
import {
  SettingsForm,
  SettingsSwitchContent,
  SettingsSwitchItem,
} from '../components/settings-form-layout'
import { SettingsPageFormActions } from '../components/settings-page-context'
import { SettingsSection } from '../components/settings-section'
import { useSettingsForm } from '../hooks/use-settings-form'
import { useUpdateOption } from '../hooks/use-update-option'

/**
 * Legacy quota-display option keys (Display Mode / Custom currency / CNY rate).
 * The single-track ledger settles in base money and the backend treats these
 * keys as frozen read-only compat: the UI never writes them back. Listed here
 * as defense-in-depth so a stale dirty field can never reach `updateOption`.
 */
const FROZEN_LEGACY_OPTION_KEYS = new Set([
  'USDExchangeRate',
  'general_setting.quota_display_type',
  'general_setting.custom_currency_symbol',
  'general_setting.custom_currency_exchange_rate',
])

const createPricingSchema = (t: (key: string) => string) =>
  z.object({
    DisplayTokenStatEnabled: z.boolean(),
    general_setting: z.object({
      base_currency_symbol: z.string().min(1, t('Base currency symbol is required')).max(8),
      billing_rate: z.coerce
        .number()
        .min(0.0001, t('Exchange rate must be greater than 0')),
    }),
  })

type PricingFormValues = z.infer<ReturnType<typeof createPricingSchema>>

type PricingSectionProps = {
  defaultValues: PricingFormValues
}

export function PricingSection({ defaultValues }: PricingSectionProps) {
  const { t } = useTranslation()
  const updateOption = useUpdateOption()

  const pricingSchema = createPricingSchema(t)

  const { form, handleSubmit, handleReset, isDirty, isSubmitting } =
    useSettingsForm<PricingFormValues>({
      resolver: zodResolver(pricingSchema) as Resolver<
        PricingFormValues,
        unknown,
        PricingFormValues
      >,
      defaultValues,
      onSubmit: async (_data, changedFields) => {
        for (const [key, value] of Object.entries(changedFields)) {
          // Frozen legacy display keys are never written back.
          if (FROZEN_LEGACY_OPTION_KEYS.has(key)) continue
          if (value === undefined || value === null) continue
          if (typeof value === 'object') continue

          let serialized: string | boolean = value as string | boolean

          if (typeof value === 'boolean') {
            serialized = String(value)
          } else if (typeof value === 'number') {
            serialized = Number.isFinite(value) ? String(value) : '0'
          }

          await updateOption.mutateAsync({
            key,
            value: serialized,
          })
        }
      },
    })

  return (
    <>
      <FormNavigationGuard when={isDirty} />

      <SettingsSection title={t('Pricing & Display')}>
        <Form {...form}>
          <SettingsForm onSubmit={handleSubmit}>
            <SettingsPageFormActions
              onSave={handleSubmit}
              onReset={handleReset}
              isSaving={updateOption.isPending || isSubmitting}
              isResetDisabled={!isDirty}
            />
            <FormDirtyIndicator isDirty={isDirty} />
            <div className='bg-muted/50 space-y-1 rounded-lg p-3 text-sm'>
              <p className='font-medium'>
                {t(
                  'Base money ledger: amounts are stored as base-currency decimals'
                )}
              </p>
              <p className='text-muted-foreground'>
                {t('Legacy display modes are frozen and read-only')}
              </p>
              <p className='text-muted-foreground'>
                {t('Only base currency symbol and billing rate affect display')}
              </p>
            </div>

            <div className='grid gap-4 sm:grid-cols-2'>
              <FormField
                control={form.control}
                name='general_setting.base_currency_symbol'
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>{t('Base Currency Symbol')}</FormLabel>
                    <FormControl>
                      <Input
                        type='text'
                        value={field.value ?? ''}
                        onChange={field.onChange}
                        name={field.name}
                        onBlur={field.onBlur}
                        ref={field.ref}
                        maxLength={8}
                        placeholder={t('e.g. $')}
                      />
                    </FormControl>
                    <FormDescription>
                      {t('Prefix used when displaying balances')}
                    </FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name='general_setting.billing_rate'
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>{t('Billing Rate')}</FormLabel>
                    <FormControl>
                      <Input
                        type='number'
                        step='0.01'
                        value={field.value ?? ''}
                        onChange={(e) =>
                          field.onChange(
                            e.target.value === ''
                              ? undefined
                              : e.target.valueAsNumber
                          )
                        }
                        name={field.name}
                        onBlur={field.onBlur}
                        ref={field.ref}
                        placeholder={t('e.g. 7 means 1 USD = 7 base units')}
                      />
                    </FormControl>
                    <FormDescription>
                      {t('USD to base currency multiplier for billing')}
                    </FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>
            <p className='text-muted-foreground text-xs'>
              {t('Stored amounts never change when display settings change')}
            </p>

            <FormField
              control={form.control}
              name='DisplayTokenStatEnabled'
              render={({ field }) => (
                <SettingsSwitchItem>
                  <SettingsSwitchContent>
                    <FormLabel>{t('Display Token Statistics')}</FormLabel>
                    <FormDescription>
                      {t('Show token usage statistics in the UI')}
                    </FormDescription>
                  </SettingsSwitchContent>
                  <FormControl>
                    <Switch
                      checked={field.value}
                      onCheckedChange={field.onChange}
                    />
                  </FormControl>
                </SettingsSwitchItem>
              )}
            />
          </SettingsForm>
        </Form>
      </SettingsSection>
    </>
  )
}
