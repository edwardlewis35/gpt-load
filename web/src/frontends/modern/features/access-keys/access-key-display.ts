import { dateFormatter } from '@modern/components/ui/intl-formatters'
import type { AccessKey, CostRule } from '@modern/api/access-keys'
import { formatNanoUSD } from '@modern/components/ui/format'
import type { SemanticTone } from '@modern/components/ui'
export function accessState(row: AccessKey & { expired?: boolean }): {
  key: string
  tone: SemanticTone
} {
  if (row.status === 'disabled') return { key: 'disabled', tone: 'neutral' }
  if (row.expired ?? (row.expires_at_ms !== null && row.expires_at_ms <= Date.now()))
    return { key: 'expired', tone: 'warning' }
  if (row.cost_limit_status?.allowed === false) return { key: 'exhausted', tone: 'danger' }
  return { key: 'active', tone: 'success' }
}
export function accessTime(value: number | null | undefined, locale: string, time = true): string {
  if (!value) return '—'
  return dateFormatter(locale, {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    ...(time ? { hour: '2-digit', minute: '2-digit' } : {}),
  }).format(value)
}
// 自定义周期开始时间对应的展示锚点：未到开始时间时显示设定值，之后显示当前对齐窗口的开始时间。
export function accessQuotaStart(
  rule: Pick<CostRule, 'period_seconds' | 'period_start_at_ms'>,
  nowMS: number,
): number | null {
  const anchor = rule.period_start_at_ms ?? 0
  if (!anchor) return null
  const periodMS = (rule.period_seconds ?? 0) * 1_000
  if (!Number.isFinite(periodMS) || periodMS <= 0 || nowMS < anchor) return anchor
  return anchor + Math.floor((nowMS - anchor) / periodMS) * periodMS
}
export function accessNanoUSD(value: string): bigint {
  const [whole = '0', fraction = ''] = value.split('.')
  return BigInt(whole) * 1000000000n + BigInt(fraction.padEnd(9, '0'))
}
export function accessUSD(value: string, locale: string): string {
  return formatNanoUSD(String(accessNanoUSD(value)), locale, 'narrowSymbol')
}
