<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import { usePageRefresh } from '@modern/app/page-refresh'
import { useAuthSession } from '@modern/features/auth/auth-session'
import HealthView from '@modern/features/health/HealthView.vue'
import UsageView from '@modern/features/usage/UsageView.vue'

const { t } = useI18n()
const session = useAuthSession()
const admin = computed(() => session.state.principalType === 'admin')
const usage = ref<InstanceType<typeof UsageView>>()
const health = ref<InstanceType<typeof HealthView>>()

usePageRefresh({
  refresh: async () => {
    await Promise.all([usage.value?.refresh(), admin.value ? health.value?.refresh() : undefined])
  },
  pending: () => Boolean(usage.value?.pending() || health.value?.pending()),
  updatedAt: () =>
    Math.max(usage.value?.updatedAt() ?? 0, health.value?.updatedAt() ?? 0) || undefined,
  autoRefresh: async () => {
    if (!usage.value) return false
    const usageOK = await usage.value.autoRefresh()
    if (!admin.value || !health.value) return usageOK
    await health.value.refresh()
    return usageOK
  },
})
</script>

<template>
  <div class="modern-overview-workspace">
    <UsageView ref="usage" embedded />
    <section v-if="admin" class="modern-overview-health" :aria-label="t('pages.health.title')">
      <h2 class="modern-overview-health-title">{{ t('pages.health.title') }}</h2>
      <HealthView ref="health" embedded />
    </section>
  </div>
</template>

<style scoped>
.modern-overview-workspace {
  display: flex;
  flex: none;
  flex-direction: column;
  width: 100%;
  min-width: 0;
}
.modern-overview-health {
  display: flex;
  flex-direction: column;
  min-width: 0;
  margin-top: var(--modern-space-6);
  padding-top: var(--modern-space-5);
  border-top: var(--modern-line-width) solid var(--modern-border);
}
.modern-overview-health-title {
  margin: 0;
  font-size: var(--modern-font-size-section);
  font-weight: var(--modern-weight-semibold);
}
</style>
