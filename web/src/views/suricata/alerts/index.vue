<template>
  <div class="art-full-height p-4">
    <ElCard shadow="never">
      <template #header>
        <div class="flex items-center justify-between gap-3 flex-wrap">
          <div>
            <div class="text-lg font-semibold">告警研判</div>
            <div class="text-sm text-[var(--el-text-color-secondary)]">
              从 eve.json 读取告警，可标记误报或已处理
            </div>
          </div>
          <div class="flex gap-2">
            <ElInput
              v-model="keyword"
              clearable
              placeholder="搜索源/目的/规则"
              style="width: 220px"
            />
            <ElSelect v-model="filter" style="width: 140px">
              <ElOption label="全部" value="all" />
              <ElOption label="待处理" value="open" />
              <ElOption label="误报" value="fp" />
              <ElOption label="已处理" value="handled" />
            </ElSelect>
          </div>
        </div>
      </template>

      <ElTable :data="filtered" stripe height="calc(100vh - 260px)" @row-click="openDetail">
        <ElTableColumn prop="time" label="时间" min-width="170" />
        <ElTableColumn label="级别" width="80">
          <template #default="{ row }">
            <span :class="sevClass(row.severity)">{{ sevLabel(row.severity) }}</span>
          </template>
        </ElTableColumn>
        <ElTableColumn label="源" min-width="140">
          <template #default="{ row }">{{ endpoint(row.src, row.sport) }}</template>
        </ElTableColumn>
        <ElTableColumn label="目的" min-width="140">
          <template #default="{ row }">{{ endpoint(row.dst, row.dport) }}</template>
        </ElTableColumn>
        <ElTableColumn prop="proto" label="协议" width="80" />
        <ElTableColumn prop="category" label="分类" min-width="140" show-overflow-tooltip />
        <ElTableColumn prop="signature" label="规则" min-width="240" show-overflow-tooltip />
        <ElTableColumn label="研判" width="100">
          <template #default="{ row }">
            <ElTag size="small" :type="actionType(row.action)">{{ actionLabel(row.action) }}</ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn label="操作" width="220" fixed="right">
          <template #default="{ row }">
            <ElButton link type="warning" @click.stop="onTriage(row.id, 'fp')">误报</ElButton>
            <ElButton link type="success" @click.stop="onTriage(row.id, 'handled')">已处理</ElButton>
            <ElButton link @click.stop="onTriage(row.id, 'open')">重开</ElButton>
          </template>
        </ElTableColumn>
      </ElTable>
    </ElCard>

    <ElDrawer v-model="drawer" title="告警详情" size="420px">
      <template v-if="current">
        <ElDescriptions :column="1" border>
          <ElDescriptionsItem label="时间">{{ current.time }}</ElDescriptionsItem>
          <ElDescriptionsItem label="级别">{{ sevLabel(current.severity) }}</ElDescriptionsItem>
          <ElDescriptionsItem label="源">
            {{ endpoint(current.src, current.sport) }}
          </ElDescriptionsItem>
          <ElDescriptionsItem label="目的">
            {{ endpoint(current.dst, current.dport) }}
          </ElDescriptionsItem>
          <ElDescriptionsItem label="协议">{{ current.proto || '-' }}</ElDescriptionsItem>
          <ElDescriptionsItem label="分类">{{ current.category || '-' }}</ElDescriptionsItem>
          <ElDescriptionsItem label="SID">{{ current.sid || '-' }}</ElDescriptionsItem>
          <ElDescriptionsItem label="规则">{{ current.signature }}</ElDescriptionsItem>
          <ElDescriptionsItem label="研判">{{ actionLabel(current.action) }}</ElDescriptionsItem>
        </ElDescriptions>
        <div class="mt-4">
          <div class="mb-2 text-sm">备注</div>
          <ElInput
            v-model="note"
            type="textarea"
            :rows="4"
            placeholder="可选填写研判说明"
          />
          <div class="flex gap-2 mt-3">
            <ElButton type="warning" @click="saveNote('fp')">标为误报</ElButton>
            <ElButton type="success" @click="saveNote('handled')">标为已处理</ElButton>
            <ElButton @click="saveNote('open')">重开</ElButton>
          </div>
        </div>
      </template>
    </ElDrawer>
  </div>
</template>

<script setup lang="ts">
  import { computed, onMounted, onUnmounted, ref } from 'vue'
  import { ElMessage } from 'element-plus'
  import { fetchSuricataAlerts, triageAlert } from '@/api/suricata'

  defineOptions({ name: 'SuricataAlerts' })

  const filter = ref('all')
  const keyword = ref('')
  const alerts = ref<Api.Suricata.Alert[]>([])
  const drawer = ref(false)
  const current = ref<Api.Suricata.Alert>()
  const note = ref('')
  let timer: number | undefined

  const filtered = computed(() =>
    alerts.value.filter((a) => {
      if (filter.value !== 'all' && a.action !== filter.value) return false
      const kw = keyword.value.trim().toLowerCase()
      if (!kw) return true
      const hay = `${a.src} ${a.dst} ${a.signature} ${a.category} ${a.sid || ''}`.toLowerCase()
      return hay.includes(kw)
    })
  )

  function sevLabel(sev: number) {
    if (sev === 1) return '高'
    if (sev === 2) return '中'
    if (sev === 3) return '低'
    return String(sev || '')
  }

  function sevClass(sev: number) {
    if (sev === 1) return 'text-red-600 font-semibold'
    if (sev === 2) return 'text-amber-600'
    return ''
  }

  function endpoint(ip: string, port?: string | number) {
    if (!ip) return ''
    return port === undefined || port === null || port === '' ? ip : `${ip}:${port}`
  }

  function actionLabel(action?: string) {
    if (action === 'fp') return '误报'
    if (action === 'handled') return '已处理'
    return '待处理'
  }

  function actionType(action?: string) {
    if (action === 'fp') return 'warning'
    if (action === 'handled') return 'success'
    return 'info'
  }

  function openDetail(row: Api.Suricata.Alert) {
    current.value = row
    note.value = row.note || ''
    drawer.value = true
  }

  async function refresh() {
    const data = await fetchSuricataAlerts()
    alerts.value = data.alerts || []
    if (current.value) {
      const next = alerts.value.find((a) => a.id === current.value?.id)
      if (next) current.value = next
    }
  }

  async function onTriage(id: string, action: string, triageNote = '') {
    await triageAlert({ id, action, note: triageNote })
    ElMessage.success('已更新研判')
    await refresh()
  }

  async function saveNote(action: string) {
    if (!current.value) return
    await onTriage(current.value.id, action, note.value)
  }

  onMounted(async () => {
    await refresh()
    timer = window.setInterval(() => {
      refresh().catch(() => undefined)
    }, 3000)
  })

  onUnmounted(() => {
    if (timer) window.clearInterval(timer)
  })
</script>
