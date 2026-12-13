<template>
  <div class="art-full-height p-4">
    <ElRow :gutter="16" class="mb-4">
      <ElCol v-for="item in cards" :key="item.label" :xs="12" :sm="12" :md="6">
        <div class="art-card relative flex flex-col justify-center h-28 px-5 mb-4">
          <span class="text-g-700 text-sm">{{ item.label }}</span>
          <div class="text-[26px] font-medium mt-2">{{ item.value }}</div>
          <div class="absolute top-0 bottom-0 right-5 m-auto size-12 rounded-xl flex-cc bg-theme/10">
            <ArtSvgIcon :icon="item.icon" class="text-xl text-theme" />
          </div>
        </div>
      </ElCol>
    </ElRow>

    <ElRow :gutter="16">
      <ElCol :xs="24" :lg="16">
        <div class="art-card p-4 mb-4">
          <div class="flex items-center justify-between mb-3">
            <div class="font-semibold">近 24 小时告警趋势</div>
            <ElTag size="small" :type="phaseType">{{ phaseLabel }}</ElTag>
          </div>
          <ArtLineChart
            height="280px"
            :data="chartData"
            :x-axis-data="chartLabels"
            :show-area-color="true"
            :smooth="true"
          />
        </div>
      </ElCol>
      <ElCol :xs="24" :lg="8">
        <div class="art-card p-4 mb-4">
          <div class="font-semibold mb-3">实例信息</div>
          <ElDescriptions :column="1" size="small">
            <ElDescriptionsItem label="容器">{{ stats?.container || '-' }}</ElDescriptionsItem>
            <ElDescriptionsItem label="模式">
              {{ (stats?.mode || 'ids').toUpperCase() }}
            </ElDescriptionsItem>
            <ElDescriptionsItem label="网卡">{{ stats?.iface || '-' }}</ElDescriptionsItem>
            <ElDescriptionsItem label="HOME_NET">{{ stats?.home_net || '-' }}</ElDescriptionsItem>
            <ElDescriptionsItem label="规则">{{ stats?.rules || '-' }}</ElDescriptionsItem>
          </ElDescriptions>
        </div>
        <div class="art-card p-4 mb-4">
          <div class="font-semibold mb-3">热门规则</div>
          <div v-if="!(stats?.top_rules || []).length" class="text-sm text-g-600">暂无告警</div>
          <div
            v-for="item in stats?.top_rules || []"
            :key="item.sid + item.signature"
            class="flex items-start justify-between gap-3 py-2 border-b border-[var(--el-border-color-lighter)] last:border-0"
          >
            <div class="min-w-0">
              <div class="text-sm truncate">{{ item.signature }}</div>
              <div class="text-xs text-g-600 mt-1">SID {{ item.sid || '-' }}</div>
            </div>
            <ElTag size="small" type="danger">{{ item.count }}</ElTag>
          </div>
        </div>
      </ElCol>
    </ElRow>
  </div>
</template>

<script setup lang="ts">
  import { computed, onMounted, onUnmounted, ref } from 'vue'
  import { fetchSuricataOverview } from '@/api/suricata'

  defineOptions({ name: 'SuricataOverview' })

  const stats = ref<Api.Suricata.OverviewStats>()
  let timer: number | undefined

  const phaseLabel = computed(() => {
    const map: Record<string, string> = {
      idle: '未运行',
      installing: '处理中',
      running: '运行中',
      error: '失败'
    }
    return map[stats.value?.phase || ''] || stats.value?.phase || '未知'
  })

  const phaseType = computed(() => {
    if (stats.value?.phase === 'running') return 'success'
    if (stats.value?.phase === 'error') return 'danger'
    if (stats.value?.phase === 'installing') return 'warning'
    return 'info'
  })

  const cards = computed(() => [
    { label: '告警总数', value: stats.value?.total ?? 0, icon: 'ri:alarm-warning-line' },
    { label: '待处理', value: stats.value?.open ?? 0, icon: 'ri:time-line' },
    { label: '高危', value: stats.value?.high ?? 0, icon: 'ri:error-warning-line' },
    { label: '已处理/误报', value: (stats.value?.handled ?? 0) + (stats.value?.fp ?? 0), icon: 'ri:checkbox-circle-line' }
  ])

  const chartLabels = computed(() => (stats.value?.timeline || []).map((i) => i.time))
  const chartData = computed(() => (stats.value?.timeline || []).map((i) => i.alerts))

  async function refresh() {
    stats.value = await fetchSuricataOverview()
  }

  onMounted(async () => {
    await refresh()
    timer = window.setInterval(() => {
      refresh().catch(() => undefined)
    }, 5000)
  })

  onUnmounted(() => {
    if (timer) window.clearInterval(timer)
  })
</script>
