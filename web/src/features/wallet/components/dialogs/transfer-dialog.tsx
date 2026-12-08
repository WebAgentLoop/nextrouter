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
import { Loader2 } from 'lucide-react'
import { useState, useEffect } from 'react'
import { useTranslation } from 'react-i18next'

import { Dialog } from '@/components/dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  formatQuota,
  getEditableQuotaStep,
  parseQuotaFromDollars,
  quotaUnitsToDollars,
} from '@/lib/format'

interface TransferDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  onConfirm: (amount: number) => Promise<boolean>
  availableQuota: number
  availableMoney?: number | null
  transferring: boolean
}

export function TransferDialog({
  open,
  onOpenChange,
  onConfirm,
  availableQuota,
  availableMoney,
  transferring,
}: TransferDialogProps) {
  const { t } = useTranslation()
  // Product semantics: affiliate rewards transfer at a minimum of 1 base
  // unit to avoid dust orders. The backend accepts 0.01, but the product
  // keeps 1, so the minimum is hardcoded in copy (see note below) rather
  // than derived from the ledger precision.
  const minimumAmount = 1
  // Money口径: ledger settles in base money; both the cap and the payload
  // are base money identity conversions (no quota bridge).
  const maximumAmount = quotaUnitsToDollars(availableQuota, availableMoney)
  const [amount, setAmount] = useState(minimumAmount)
  // Ledger precision is decimal(24,8): normalize the payload to 8dp so the
  // request never carries float noise beyond money precision.
  const transferQuota = parseQuotaFromDollars(
    Number.isFinite(amount) ? Number(amount.toFixed(8)) : amount
  )
  const availableQuotaUnits =
    availableQuota > 0 ? availableQuota : transferQuota
  const canTransfer =
    Number.isFinite(amount) &&
    amount >= minimumAmount &&
    amount <= maximumAmount &&
    transferQuota > 0 &&
    transferQuota <= availableQuotaUnits

  useEffect(() => {
    if (open) {
      // eslint-disable-next-line react-hooks/set-state-in-effect
      setAmount(minimumAmount)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open])

  const handleConfirm = async () => {
    if (!canTransfer) return

    const success = await onConfirm(transferQuota)
    if (success) {
      onOpenChange(false)
    }
  }

  return (
    <Dialog
      open={open}
      onOpenChange={onOpenChange}
      title={t('Transfer Rewards')}
      description={t('Move affiliate rewards to your main balance')}
      contentClassName='max-sm:w-[calc(100vw-1.5rem)] sm:max-w-md'
      titleClassName='text-xl font-semibold'
      footerClassName='grid grid-cols-2 gap-2 sm:flex'
      contentHeight='auto'
      bodyClassName='space-y-4'
      footer={
        <>
          <Button
            variant='outline'
            onClick={() => onOpenChange(false)}
            disabled={transferring}
          >
            {t('Cancel')}
          </Button>
          <Button onClick={handleConfirm} disabled={transferring || !canTransfer}>
            {transferring && <Loader2 className='mr-2 h-4 w-4 animate-spin' />}
            {t('Transfer')}
          </Button>
        </>
      }
    >
      <div className='space-y-4 py-3 sm:space-y-6 sm:py-4'>
        <div className='space-y-2'>
          <Label className='text-muted-foreground text-xs font-medium tracking-wider uppercase'>
            {t('Available Rewards')}
          </Label>
          <div className='text-2xl font-semibold'>
            {formatQuota(availableQuota, availableMoney)}
          </div>
          <p className='text-muted-foreground text-xs'>
            {t('Available balance is shown in base money')}
          </p>
        </div>

        <div className='space-y-3'>
          <Label
            htmlFor='transfer-amount'
            className='text-muted-foreground text-xs font-medium tracking-wider uppercase'
          >
            {t('Transfer Amount')}
          </Label>
          <Input
            id='transfer-amount'
            type='number'
            value={amount}
            onChange={(e) => setAmount(Number(e.target.value))}
            min={minimumAmount}
            max={maximumAmount}
            step={getEditableQuotaStep()}
            className='font-mono text-lg'
          />
          <p className='text-muted-foreground text-xs'>
            {t('Minimum:')} {formatQuota(parseQuotaFromDollars(minimumAmount), minimumAmount)}
          </p>
          <p className='text-muted-foreground text-xs'>
            {t('Minimum transfer is 1 base unit to avoid dust orders')}
          </p>
          <p className='text-muted-foreground text-xs'>
            {t('Supports up to 8 decimal places')}
          </p>
        </div>
      </div>
    </Dialog>
  )
}
