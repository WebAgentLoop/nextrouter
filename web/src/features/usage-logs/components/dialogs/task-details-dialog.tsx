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
import { Shield01Icon, Wrench01Icon } from '@hugeicons/core-free-icons'
import { HugeiconsIcon } from '@hugeicons/react'
import { Check, Clock3, Copy, Info, TriangleAlert } from 'lucide-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { Dialog } from '@/components/dialog'
import { StatusBadge } from '@/components/status-badge'
import { Button } from '@/components/ui/button'
import { IconBadge } from '@/components/ui/icon-badge'
import { Label } from '@/components/ui/label'
import { useCopyToClipboard } from '@/hooks/use-copy-to-clipboard'
import {
  formatLogQuota,
  formatTimestampToDate,
  formatUseTime,
} from '@/lib/format'
import { translateServerText } from '@/lib/server-error-message'
import { cn } from '@/lib/utils'

import { taskActionMapper, taskStatusMapper } from '../../lib/mappers'
import { calculateTaskTiming } from '../../lib/task-timing'
import { resolveTaskDetailAccess } from '../../lib/task-details'
import type { TaskLog } from '../../types'
import { PluginAuthorLink } from '../plugin-author-link'

function DetailRow(props: {
  label: React.ReactNode
  value: React.ReactNode
  mono?: boolean
}) {
  return (
    <div className='grid min-w-0 grid-cols-[6rem_minmax(0,1fr)] gap-2 text-sm sm:grid-cols-[8rem_minmax(0,1fr)]'>
      <span className='text-muted-foreground text-xs'>{props.label}</span>
      <span
        className={cn(
          'min-w-0 text-xs break-all sm:wrap-break-word',
          props.mono && 'font-mono'
        )}
      >
        {props.value}
      </span>
    </div>
  )
}

function DetailSection(props: {
  label: string
  icon?: ReactNode
  children: ReactNode
  destructive?: boolean
}) {
  return (
    <section className='min-w-0 space-y-1.5'>
      <Label className='flex items-center gap-1.5 text-xs font-semibold'>
        {props.icon}
        {props.label}
      </Label>
      <div
        className={cn(
          'bg-muted/30 min-w-0 space-y-1.5 rounded-md border p-2.5',
          props.destructive && 'border-destructive/20'
        )}
      >
        {props.children}
      </div>
    </section>
  )
}

function formatTaskTimestamp(value?: number): string {
  return value ? formatTimestampToDate(value, 'seconds') : '-'
}

interface TaskDetailsDialogProps {
  log: TaskLog
  isAdmin: boolean
  isRoot: boolean
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function TaskDetailsDialog(props: TaskDetailsDialogProps) {
  const { t } = useTranslation()
  const isAdmin = props.isAdmin
  const isRoot = props.isRoot
  const { copiedText, copyToClipboard } = useCopyToClipboard({ notify: false })
  const timing = calculateTaskTiming(
    props.log.submit_time,
    props.log.start_time,
    props.log.finish_time
  )
  const access = resolveTaskDetailAccess(props.log, isAdmin, isRoot)
  const plugin = access.plugin
  const runtime = access.runtime
  const properties = props.log.properties
  const statusLabel = t(
    taskStatusMapper.getLabel(
      props.log.status,
      props.log.status || 'Submitting'
    )
  )
  const failReasonText = props.log.fail_reason
    ? translateServerText(t, props.log.fail_reason)
    : ''

  return (
    <Dialog
      open={props.open}
      onOpenChange={props.onOpenChange}
      title={
        <span className='flex items-center gap-2'>
          {t('Task Details')}
          <StatusBadge
            label={statusLabel}
            variant={taskStatusMapper.getVariant(props.log.status)}
            size='sm'
            copyable={false}
          />
        </span>
      }
      description={t('View the complete details for this task')}
      contentClassName='min-w-0 overflow-hidden sm:max-w-2xl'
      contentHeight='min(72dvh, 720px)'
      bodyClassName='pr-2 sm:pr-4'
    >
      <div className='space-y-3'>
        <DetailSection
          label={t('Basic Information')}
          icon={
            <IconBadge tone='neutral' size='xs'>
              <Info className='size-3' />
            </IconBadge>
          }
        >
          <DetailRow label={t('Task ID')} value={props.log.task_id} mono />
          <DetailRow
            label={t('Platform')}
            value={t(props.log.platform)}
          />
          <DetailRow
            label={t('Action')}
            value={t(taskActionMapper.getLabel(props.log.action))}
          />
          <DetailRow
            label={t('Status')}
            value={
              <StatusBadge
                label={statusLabel}
                variant={taskStatusMapper.getVariant(props.log.status)}
                size='sm'
                copyable={false}
              />
            }
          />
          <DetailRow
            label={t('Progress')}
            value={props.log.progress || '-'}
            mono
          />
          <DetailRow
            label={t('Submit Time')}
            value={formatTaskTimestamp(props.log.submit_time)}
            mono
          />
          <DetailRow
            label={t('Start Time')}
            value={formatTaskTimestamp(props.log.start_time)}
            mono
          />
          <DetailRow
            label={t('Finish Time')}
            value={formatTaskTimestamp(props.log.finish_time)}
            mono
          />
          {props.log.attempts ? (
            <DetailRow
              label={t('Execution attempts')}
              value={props.log.attempts}
              mono
            />
          ) : null}
          {properties?.origin_model_name ? (
            <DetailRow
              label={t('Original Model')}
              value={properties.origin_model_name}
              mono
            />
          ) : null}
          {properties?.upstream_model_name ? (
            <DetailRow
              label={t('Actual Model')}
              value={properties.upstream_model_name}
              mono
            />
          ) : null}
        </DetailSection>

        <DetailSection
          label={t('Timing')}
          icon={
            <IconBadge tone='neutral' size='xs'>
              <Clock3 className='size-3' />
            </IconBadge>
          }
        >
          <DetailRow
            label={t('Total duration')}
            value={
              timing.totalDurationSec == null
                ? '-'
                : formatUseTime(timing.totalDurationSec)
            }
            mono
          />
          <DetailRow
            label={t('Queue duration')}
            value={
              timing.queueDurationSec == null
                ? '-'
                : formatUseTime(timing.queueDurationSec)
            }
            mono
          />
          <DetailRow
            label={t('Execution duration (latest attempt)')}
            value={
              timing.executionDurationSec == null
                ? '-'
                : formatUseTime(timing.executionDurationSec)
            }
            mono
          />
        </DetailSection>

        {props.log.fail_reason ? (
          <DetailSection
            label={t('Fail Reason')}
            icon={
              <IconBadge tone='destructive' size='xs'>
                <TriangleAlert className='size-3' />
              </IconBadge>
            }
            destructive
          >
            <div className='flex min-w-0 items-start gap-2'>
              <p className='text-destructive min-w-0 flex-1 text-xs leading-relaxed break-all whitespace-pre-wrap'>
                {failReasonText}
              </p>
              <Button
                variant='ghost'
                size='icon-sm'
                className='shrink-0'
                onClick={() => copyToClipboard(failReasonText)}
                title={t('Copy to clipboard')}
                aria-label={t('Copy to clipboard')}
              >
                {copiedText === failReasonText ? (
                  <Check className='size-3.5' />
                ) : (
                  <Copy className='size-3.5' />
                )}
              </Button>
            </div>
          </DetailSection>
        ) : null}

        {isAdmin ? (
          <DetailSection
            label={t('Admin Only')}
            icon={
              <HugeiconsIcon
                icon={Shield01Icon}
                className='size-3.5 text-blue-500'
                strokeWidth={2}
              />
            }
          >
            <DetailRow
              label={t('User')}
              value={props.log.username || String(props.log.user_id)}
            />
            <DetailRow
              label={t('Channel')}
              value={`#${props.log.channel_id}`}
              mono
            />
            <DetailRow label={t('Group')} value={props.log.group || '-'} />
            <DetailRow
              label={t('Quota')}
              value={formatLogQuota(props.log.quota, props.log.money ?? props.log.quota)}
              mono
            />
            {props.log.admin_info?.request_id ? (
              <DetailRow
                label={t('Request ID')}
                value={props.log.admin_info.request_id}
                mono
              />
            ) : null}
            {props.log.admin_info?.request_path ? (
              <DetailRow
                label={t('Request Path')}
                value={props.log.admin_info.request_path}
                mono
              />
            ) : null}
            {plugin ? (
              <>
                <DetailRow
                  label={t('Task Plugin')}
                  value={plugin.name || plugin.key}
                />
                <DetailRow label={t('Plugin key')} value={plugin.key} mono />
                <DetailRow
                  label={t('Version')}
                  value={plugin.version || '-'}
                  mono
                />
                {plugin.author ? (
                  <DetailRow
                    label={t('Plugin author')}
                    value={<PluginAuthorLink author={plugin.author} showUrl />}
                  />
                ) : null}
              </>
            ) : null}
          </DetailSection>
        ) : null}

        {isRoot && props.log.root_info ? (
          <DetailSection
            label={t('Root Diagnostics')}
            icon={
              <HugeiconsIcon
                icon={Wrench01Icon}
                className='size-3.5 text-amber-500'
                strokeWidth={2}
              />
            }
          >
            {runtime ? (
              <>
                <DetailRow
                  label={t('API Version')}
                  value={String(runtime.api_version)}
                  mono
                />
                <DetailRow
                  label={t('Plugin Generation')}
                  value={String(runtime.generation)}
                  mono
                />
              </>
            ) : null}
            {access.upstreamTaskId ? (
              <DetailRow
                label={t('Upstream Task ID')}
                value={access.upstreamTaskId}
                mono
              />
            ) : null}
            {access.nodeName ? (
              <DetailRow label={t('Node Name')} value={access.nodeName} mono />
            ) : null}
          </DetailSection>
        ) : null}
      </div>
    </Dialog>
  )
}
