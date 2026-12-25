<script setup lang="ts">
import { useQuery } from '@tanstack/vue-query'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import { getLogs } from '@modern/api/logs'
import { useApiClient } from '@shared/http/client-context'
import { AppBadge, AppButton, AppCollectionState, AppOverflowText } from '@modern/components/ui'
import { exactLogMoney, logDuration, logStatusTone, logTime } from '../logs/log-display'

const props = defineProps<{ accessKeyId: number }>()
const { t, locale } = useI18n()
const router = useRouter()
const client = useApiClient()
const query = useQuery({
  queryKey: computed(() => ['modern', 'access-key-recent-logs', props.accessKeyId]),
  queryFn: ({ signal }) => {
    const to = Math.floor(Date.now() / 1000) * 1000
    return getLogs(
      client,
      {
        access_key_id: String(props.accessKeyId),
        from_ms: String(to - 7 * 24 * 60 * 60 * 1000),
        to_ms: String(to),
        limit: '20',
      },
      1,
      signal,
    )
  },
})
const rows = computed(() => query.data.value?.items ?? [])
function openAll(): void {
  void router.push({
    name: 'modern-logs',
    query: { access_key_id: String(props.accessKeyId), preset: '7d' },
  })
}
function openLog(id: string): void {
  void router.push({
    name: 'modern-logs',
    query: { access_key_id: String(props.accessKeyId), preset: '7d', detail: id },
  })
}
</script>

<template>
  <div class="modern-access-recent-logs">
    <div class="modern-access-recent-logs-toolbar">
      <strong class="modern-access-recent-logs-title">{{ t('accessKeys.recentLogsTitle') }}</strong>
      <AppButton variant="ghost" size="xs" @click="openAll">{{
        t('accessKeys.recentLogsViewAll')
      }}</AppButton>
    </div>
    <p class="modern-access-recent-logs-hint">{{ t('accessKeys.recentLogsHint') }}</p>
    <AppCollectionState v-if="query.isPending.value" :title="t('ui.loading')" loading />
    <AppCollectionState v-else-if="query.isError.value" :title="t('logs.loadFailed')" error>
      <AppButton @click="query.refetch()">{{ t('ui.retry') }}</AppButton>
    </AppCollectionState>
    <p v-else-if="!rows.length" class="modern-access-recent-logs-empty">
      {{ t('accessKeys.recentLogsEmpty') }}
    </p>
    <ul v-else class="modern-access-recent-log-list">
      <li v-for="row in rows" :key="row.request_id">
        <AppButton
          variant="ghost"
          class="modern-access-recent-log"
          @click="openLog(row.request_id)"
        >
          <span class="modern-access-recent-log__top">
            <span class="modern-access-recent-log__time">{{
              logTime(row.completed_at_ms, locale)
            }}</span>
            <AppBadge :tone="logStatusTone[row.status]" size="xs" dot>{{
              t('logs.values.' + row.status)
            }}</AppBadge>
            <span class="modern-access-recent-log__model"
              ><AppOverflowText :text="row.upstream_model || row.client_model || '—'"
            /></span>
          </span>
          <span class="modern-access-recent-log__meta">
            <span
              >{{ t('logs.columns.duration_ms') }} {{ logDuration(row.duration_ms, locale) }}</span
            >
            <span>{{ t('logs.columns.status_code') }} {{ row.status_code }}</span>
            <span>
              {{ t('logs.columns.estimated_cost_nano_usd') }}
              {{ exactLogMoney(row.estimated_cost_nano_usd) }}
            </span>
          </span>
        </AppButton>
      </li>
    </ul>
  </div>
</template>

<style scoped>
.modern-access-recent-logs {
  display: grid;
  gap: var(--modern-space-2);
  min-width: 0;
}
.modern-access-recent-logs-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--modern-space-2);
  color: var(--modern-muted);
  font-size: var(--modern-font-size-small);
}
.modern-access-recent-logs-title {
  color: var(--modern-text);
  font-size: var(--modern-font-size-body);
  font-weight: var(--modern-weight-semibold);
}
.modern-access-recent-logs-hint {
  margin: 0;
  color: var(--modern-muted);
  font-size: var(--modern-font-size-caption);
}
.modern-access-recent-logs-empty {
  margin: 0;
  color: var(--modern-muted);
  font-size: var(--modern-font-size-small);
}
.modern-access-recent-log-list {
  display: grid;
  margin: 0;
  padding: 0;
  border: var(--modern-line-width) solid var(--modern-border);
  border-radius: var(--modern-radius-control);
  list-style: none;
  overflow: hidden;
}
.modern-access-recent-log {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  width: 100%;
  gap: var(--modern-space-1);
  align-items: stretch;
  justify-items: stretch;
  border: 0;
  border-bottom: var(--modern-line-width) solid var(--modern-border);
  background: transparent;
  padding: var(--modern-space-2) var(--modern-space-3);
  color: var(--modern-text);
  cursor: pointer;
  font: inherit;
  text-align: left;
}
.modern-access-recent-log-list li:last-child .modern-access-recent-log {
  border-bottom: 0;
}
.modern-access-recent-log:hover {
  background: var(--modern-control-hover);
}
.modern-access-recent-log__top {
  display: flex;
  align-items: center;
  min-width: 0;
  gap: var(--modern-space-2);
}
.modern-access-recent-log__time {
  color: var(--modern-muted);
  font-size: var(--modern-font-size-caption);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.modern-access-recent-log__model {
  flex: 1;
  min-width: 0;
  font-size: var(--modern-font-size-small);
  font-weight: var(--modern-weight-medium);
}
.modern-access-recent-log__meta {
  display: flex;
  flex-wrap: wrap;
  gap: var(--modern-space-1) var(--modern-space-3);
  color: var(--modern-muted);
  font-size: var(--modern-font-size-caption);
  font-variant-numeric: tabular-nums;
}
</style>
