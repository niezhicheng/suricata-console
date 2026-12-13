<template>
  <div class="art-full-height p-4">
    <ElCard shadow="never" class="h-full">
      <template #header>
        <div class="flex items-center justify-between gap-3">
          <div>
            <div class="text-lg font-semibold">引擎日志</div>
            <div class="text-sm text-[var(--el-text-color-secondary)]">
              来源：{{ logs?.source || '-' }}
            </div>
          </div>
          <div class="flex gap-2">
            <ElButton :loading="loading" @click="refresh">刷新</ElButton>
          </div>
        </div>
      </template>
      <pre class="log-box">{{ logs?.text || '暂无日志' }}</pre>
    </ElCard>
  </div>
</template>

<script setup lang="ts">
  import { onMounted, onUnmounted, ref } from 'vue'
  import { fetchSuricataLogs } from '@/api/suricata'

  defineOptions({ name: 'SuricataLogs' })

  const loading = ref(false)
  const logs = ref<Api.Suricata.LogsResult>()
  let timer: number | undefined

  async function refresh() {
    loading.value = true
    try {
      logs.value = await fetchSuricataLogs(250)
    } finally {
      loading.value = false
    }
  }

  onMounted(async () => {
    await refresh()
    timer = window.setInterval(() => {
      refresh().catch(() => undefined)
    }, 4000)
  })

  onUnmounted(() => {
    if (timer) window.clearInterval(timer)
  })
</script>

<style scoped>
  .log-box {
    margin: 0;
    height: calc(100vh - 260px);
    overflow: auto;
    padding: 12px 14px;
    border-radius: 8px;
    background: var(--el-fill-color-darker);
    color: var(--el-text-color-primary);
    font-size: 12px;
    line-height: 1.55;
    white-space: pre-wrap;
    word-break: break-all;
  }
</style>
