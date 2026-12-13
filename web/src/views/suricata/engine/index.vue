<template>
  <!-- 不用 art-full-height：固定高度 + ElCard overflow:hidden 会裁掉绑核/按钮/实例状态 -->
  <div class="engine-page p-4">
    <ElCard shadow="never" class="mb-4 engine-card">
      <template #header>
        <div class="flex items-center justify-between gap-3 flex-wrap">
          <div>
            <div class="text-lg font-semibold">引擎管控</div>
            <div class="text-sm text-[var(--el-text-color-secondary)]">
              AF_PACKET / DPDK 采集、模式、CPU 亲和。DPDK 需巨页 +（建议）IOMMU，并把 PCI 绑到 vfio-pci。
            </div>
          </div>
          <ElTag :type="phaseType">{{ phaseLabel }}</ElTag>
        </div>
      </template>

      <ElForm label-position="top">
        <div class="grid grid-cols-1 gap-x-4 gap-y-1 md:grid-cols-2 xl:grid-cols-4">
          <ElFormItem label="采集方式">
            <ElRadioGroup v-model="form.capture_method">
              <ElRadioButton value="af-packet">AF_PACKET</ElRadioButton>
              <ElRadioButton value="dpdk">DPDK</ElRadioButton>
            </ElRadioGroup>
          </ElFormItem>
          <ElFormItem label="工作模式">
            <ElRadioGroup v-model="form.mode">
              <ElRadioButton value="ids">IDS 检测</ElRadioButton>
              <ElRadioButton value="ips">IPS 阻断</ElRadioButton>
            </ElRadioGroup>
          </ElFormItem>
          <ElFormItem label="内网网段 HOME_NET">
            <ElInput v-model="form.home_net" placeholder="192.168.1.0/24" />
          </ElFormItem>
          <ElFormItem v-if="form.capture_method === 'af-packet'" label="采集口">
            <ElSelect v-model="form.capture_iface" class="w-full" filterable>
              <ElOption
                v-for="item in status?.interfaces || []"
                :key="'c-' + item.name"
                :label="ifaceLabel(item)"
                :value="item.name"
              />
            </ElSelect>
            <div class="text-xs text-[var(--el-text-color-secondary)] mt-1">
              镜像口 / 旁路口，建议用不配业务 IP 的网卡
            </div>
          </ElFormItem>
          <ElFormItem v-else label="DPDK 采集口（PCI）">
            <ElSelect v-model="form.capture_iface" class="w-full" filterable allow-create>
              <ElOption
                v-for="item in dpdkDevices"
                :key="'dc-' + item.pci"
                :label="pciLabel(item)"
                :value="item.pci"
              />
            </ElSelect>
            <div class="text-xs text-[var(--el-text-color-secondary)] mt-1">
              选已绑 vfio-pci 的 PCI；勿选管理口，否则会掉线
            </div>
          </ElFormItem>
          <ElFormItem v-if="form.capture_method === 'af-packet'" label="阻断口">
            <ElSelect
              v-model="form.block_iface"
              class="w-full"
              filterable
              clearable
              :disabled="form.mode !== 'ips'"
              placeholder="IPS 模式必填"
            >
              <ElOption
                v-for="item in status?.interfaces || []"
                :key="'b-' + item.name"
                :label="ifaceLabel(item)"
                :value="item.name"
                :disabled="item.name === form.capture_iface"
              />
            </ElSelect>
          </ElFormItem>
          <ElFormItem v-else label="DPDK 阻断口（PCI）">
            <ElSelect
              v-model="form.block_iface"
              class="w-full"
              filterable
              clearable
              allow-create
              :disabled="form.mode !== 'ips'"
              placeholder="IPS 模式必填"
            >
              <ElOption
                v-for="item in dpdkDevices"
                :key="'db-' + item.pci"
                :label="pciLabel(item)"
                :value="item.pci"
                :disabled="item.pci === form.capture_iface"
              />
            </ElSelect>
          </ElFormItem>
        </div>

        <div class="mb-3">
          <div class="font-medium mb-1">网卡 / NUMA / CPU 拓扑</div>
          <div class="text-sm text-[var(--el-text-color-secondary)] mb-2">
            选采集口时看它落在哪个 NUMA，再把收包核/工作核绑到同节点 CPU，跨 NUMA 会慢。
            当前
            {{ (status?.cpu?.numa_nodes || []).length || 1 }} 个 NUMA 节点、
            {{ status?.cpu?.count || 0 }} 核。
          </div>
          <ElTable :data="topologyRows" size="small" stripe class="mb-2">
            <ElTableColumn prop="name" label="网卡" min-width="90" />
            <ElTableColumn prop="pci" label="PCI" min-width="120" />
            <ElTableColumn label="NUMA" width="90">
              <template #default="{ row }">
                <ElTag size="small" :type="row.numaHighlight ? 'success' : 'info'">
                  node {{ row.numaDisplay }}
                </ElTag>
              </template>
            </ElTableColumn>
            <ElTableColumn prop="cpusText" label="本节点 CPU" min-width="200" show-overflow-tooltip />
            <ElTableColumn prop="addrsText" label="地址" min-width="140" show-overflow-tooltip />
            <ElTableColumn label="用途" width="120">
              <template #default="{ row }">
                <ElTag v-if="row.isCapture" size="small" type="primary">采集口</ElTag>
                <ElTag v-else-if="row.isBlock" size="small" type="warning">阻断口</ElTag>
                <span v-else class="text-xs text-[var(--el-text-color-secondary)]">-</span>
              </template>
            </ElTableColumn>
            <ElTableColumn label="操作" width="130" fixed="right">
              <template #default="{ row }">
                <ElButton link type="primary" size="small" @click="applyPresetForNUMA(row.numaRaw)">
                  按此 NUMA 绑核
                </ElButton>
              </template>
            </ElTableColumn>
          </ElTable>
          <div v-if="captureTopologyHint" class="text-sm text-[var(--el-color-primary)] mb-1">
            {{ captureTopologyHint }}
          </div>
        </div>

        <div class="mb-2 flex items-center justify-between gap-3 flex-wrap">
          <div>
            <div class="font-medium">CPU 亲和</div>
            <div class="text-sm text-[var(--el-text-color-secondary)]">
              下拉选项已标注 NUMA；优先选与采集口同节点的核。
            </div>
          </div>
          <ElSwitch v-model="form.affinity.enabled" active-text="启用绑核" inactive-text="自动调度" />
        </div>

        <div v-if="form.affinity.enabled" class="mb-3">
          <div class="grid grid-cols-1 gap-x-4 gap-y-1 md:grid-cols-3">
            <ElFormItem label="管理核 management">
              <ElSelect
                v-model="form.affinity.management"
                class="w-full"
                multiple
                collapse-tags
                collapse-tags-tooltip
                :max-collapse-tags="2"
              >
                <ElOption
                  v-for="cpu in cpuOptionItems"
                  :key="'m-' + cpu.value"
                  :label="cpu.label"
                  :value="cpu.value"
                />
              </ElSelect>
            </ElFormItem>
            <ElFormItem label="收包核 receive">
              <ElSelect
                v-model="form.affinity.receive"
                class="w-full"
                multiple
                collapse-tags
                collapse-tags-tooltip
                :max-collapse-tags="2"
              >
                <ElOption
                  v-for="cpu in cpuOptionItems"
                  :key="'r-' + cpu.value"
                  :label="cpu.label"
                  :value="cpu.value"
                />
              </ElSelect>
            </ElFormItem>
            <ElFormItem label="工作核 worker / detect">
              <ElSelect
                v-model="form.affinity.worker"
                class="w-full"
                multiple
                collapse-tags
                collapse-tags-tooltip
                :max-collapse-tags="3"
              >
                <ElOption
                  v-for="cpu in cpuOptionItems"
                  :key="'w-' + cpu.value"
                  :label="cpu.label"
                  :value="cpu.value"
                />
              </ElSelect>
            </ElFormItem>
          </div>
          <div class="flex flex-wrap gap-2">
            <ElButton size="small" type="primary" plain @click="applyPresetForCapture">
              按当前采集口 NUMA 推荐
            </ElButton>
            <ElButton size="small" @click="applyPreset('balanced')">
              推荐：1 管理/收包 + 其余工作核
            </ElButton>
            <ElButton size="small" @click="applyPreset('all-worker')">全部核都给工作核</ElButton>
          </div>
        </div>

        <div class="flex flex-wrap gap-2">
          <ElButton type="primary" :loading="loading" @click="onStart">启动 / 按配置重启</ElButton>
          <ElButton :loading="loading" @click="onStop">停止</ElButton>
          <ElButton :loading="loading" @click="onTest">发送测试流量</ElButton>
        </div>
      </ElForm>

      <ElAlert
        v-if="status?.step"
        class="mt-4"
        :title="status.step + (status.rules ? ' · ' + status.rules : '')"
        type="info"
        :closable="false"
        show-icon
      />
      <ElAlert
        v-if="status?.phase === 'error'"
        class="mt-3"
        :title="status.error || '启动失败'"
        type="error"
        :closable="false"
        show-icon
      />
    </ElCard>

    <ElCard shadow="never" class="mb-4 engine-card">
      <template #header>
        <div class="flex items-center justify-between gap-3 flex-wrap">
          <div>
            <div class="font-semibold">DPDK 环境</div>
            <div class="text-sm text-[var(--el-text-color-secondary)]">
              探测镜像 / 巨页 / IOMMU / vfio，并可写 GRUB、分配巨页、绑定 PCI
            </div>
          </div>
          <div class="flex items-center gap-2">
            <ElTag :type="dpdk?.ready ? 'success' : 'warning'" size="small">
              {{ dpdk?.ready ? '可启动 DPDK' : '未就绪' }}
            </ElTag>
            <ElTag v-if="dpdk?.image_support" type="success" size="small">镜像支持 DPDK</ElTag>
            <ElTag v-else type="danger" size="small">镜像无 DPDK</ElTag>
          </div>
        </div>
      </template>

      <ElDescriptions :column="2" border class="mb-4">
        <ElDescriptionsItem label="2M 巨页">
          {{ dpdk?.hugepages?.total_2m || 0 }} 页 / 空闲 {{ dpdk?.hugepages?.free_2m || 0 }}
        </ElDescriptionsItem>
        <ElDescriptionsItem label="1G 巨页">
          {{ dpdk?.hugepages?.total_1g || 0 }} 页 / 空闲 {{ dpdk?.hugepages?.free_1g || 0 }}
        </ElDescriptionsItem>
        <ElDescriptionsItem label="hugepages 挂载">
          {{ dpdk?.hugepages?.mounted ? dpdk.hugepages.mount_path || '/dev/hugepages' : '未挂载' }}
        </ElDescriptionsItem>
        <ElDescriptionsItem label="IOMMU">
          cmdline
          {{ dpdk?.iommu?.enabled_in_cmdline ? '已开' : '未开' }}
          · groups {{ dpdk?.iommu?.group_count || 0 }}
          · {{ dpdk?.iommu?.vendor_hint || '-' }}
        </ElDescriptionsItem>
        <ElDescriptionsItem label="vfio">
          module {{ dpdk?.vfio?.module_loaded ? '✓' : '✗' }} · vfio-pci
          {{ dpdk?.vfio?.pci_loaded ? '✓' : '✗' }} · /dev/vfio
          {{ dpdk?.vfio?.dev_exists ? '✓' : '✗' }}
        </ElDescriptionsItem>
        <ElDescriptionsItem label="GRUB">
          {{ dpdk?.grub?.applied ? '已写入 DPDK 参数' : '未写入' }}
          <span v-if="dpdk?.grub?.needs_reboot" class="text-amber-600"> · 需重启生效</span>
        </ElDescriptionsItem>
      </ElDescriptions>

      <ElAlert
        v-for="(msg, idx) in dpdk?.blocking || []"
        :key="'b-' + idx"
        class="mb-2"
        type="error"
        :title="msg"
        :closable="false"
        show-icon
      />
      <ElAlert
        v-for="(msg, idx) in dpdk?.warnings || []"
        :key="'w-' + idx"
        class="mb-2"
        type="warning"
        :title="msg"
        :closable="false"
        show-icon
      />

      <div class="mb-3">
        <div class="text-sm font-medium mb-1">建议写入 GRUB 的参数</div>
        <ElInput
          type="textarea"
          :rows="2"
          readonly
          :model-value="dpdk?.grub?.proposed_extra || ''"
        />
        <div class="text-xs text-[var(--el-text-color-secondary)] mt-1">
          当前 cmdline：{{ dpdk?.grub?.current_cmdline || '-' }}
        </div>
      </div>

      <div class="flex flex-wrap gap-2 mb-4">
        <ElInputNumber v-model="hugepageCount" :min="256" :max="4096" :step="256" />
        <ElButton :loading="dpdkLoading" @click="onAllocHugepages">立即分配 2M 巨页</ElButton>
        <ElButton type="warning" :loading="dpdkLoading" @click="onApplyGRUB">
          写入 GRUB（重启后生效）
        </ElButton>
        <ElCheckbox v-model="allowUnsafe">绑卡时允许 unsafe-noiommu（无 IOMMU 虚拟机）</ElCheckbox>
      </div>

      <ElTable :data="dpdkDevices" stripe size="small">
        <ElTableColumn prop="pci" label="PCI" min-width="130" />
        <ElTableColumn label="内核网卡" min-width="100">
          <template #default="{ row }">{{ row.kernel_if || '-' }}</template>
        </ElTableColumn>
        <ElTableColumn prop="driver" label="驱动" min-width="100" />
        <ElTableColumn label="NUMA" width="90">
          <template #default="{ row }">
            node {{ row.numa_node != null && row.numa_node >= 0 ? row.numa_node : 0
            }}{{ row.numa_node != null && row.numa_node < 0 ? '*' : '' }}
          </template>
        </ElTableColumn>
        <ElTableColumn label="本节点 CPU" min-width="160" show-overflow-tooltip>
          <template #default="{ row }">{{ formatCores(row.cpus) }}</template>
        </ElTableColumn>
        <ElTableColumn label="地址" min-width="160">
          <template #default="{ row }">{{ (row.addrs || []).join(', ') || '-' }}</template>
        </ElTableColumn>
        <ElTableColumn label="IOMMU" width="90">
          <template #default="{ row }">{{ row.iommu_group || '-' }}</template>
        </ElTableColumn>
        <ElTableColumn label="状态" width="100">
          <template #default="{ row }">
            <ElTag size="small" :type="row.bound_vfio ? 'success' : 'info'">
              {{ row.bound_vfio ? 'vfio-pci' : '内核' }}
            </ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn label="操作" width="180" fixed="right">
          <template #default="{ row }">
            <ElButton
              v-if="!row.bound_vfio"
              link
              type="primary"
              @click="onBindPCI(row.pci, 'bind')"
            >
              绑到 vfio
            </ElButton>
            <ElButton v-else link type="warning" @click="onBindPCI(row.pci, 'unbind')">
              解绑回内核
            </ElButton>
          </template>
        </ElTableColumn>
      </ElTable>
    </ElCard>

    <ElCard shadow="never" class="engine-card">
      <template #header>实例状态</template>
      <ElDescriptions :column="2" border>
        <ElDescriptionsItem label="容器">{{ status?.container || '-' }}</ElDescriptionsItem>
        <ElDescriptionsItem label="模式">{{ (status?.mode || 'ids').toUpperCase() }}</ElDescriptionsItem>
        <ElDescriptionsItem label="采集方式">
          {{ (status?.capture_method || 'af-packet').toUpperCase() }}
        </ElDescriptionsItem>
        <ElDescriptionsItem label="采集口">
          {{ status?.capture_iface || status?.iface || '-' }}
        </ElDescriptionsItem>
        <ElDescriptionsItem label="阻断口">{{ status?.block_iface || '-' }}</ElDescriptionsItem>
        <ElDescriptionsItem label="HOME_NET">{{ status?.home_net || '-' }}</ElDescriptionsItem>
        <ElDescriptionsItem label="绑核">
          {{ status?.affinity?.enabled ? '已启用' : '未启用' }}
        </ElDescriptionsItem>
        <ElDescriptionsItem label="管理核">
          {{ formatCores(status?.affinity?.management) }}
        </ElDescriptionsItem>
        <ElDescriptionsItem label="收包核">
          {{ formatCores(status?.affinity?.receive) }}
        </ElDescriptionsItem>
        <ElDescriptionsItem label="工作核" :span="2">
          {{ formatCores(status?.affinity?.worker) }}
        </ElDescriptionsItem>
      </ElDescriptions>
    </ElCard>
  </div>
</template>

<script setup lang="ts">
  import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
  import { ElMessage, ElMessageBox } from 'element-plus'
  import {
    allocateSuricataHugepages,
    applySuricataGRUB,
    bindSuricataPCI,
    fetchSuricataStatus,
    startSuricata,
    stopSuricata,
    testSuricataTraffic
  } from '@/api/suricata'

  defineOptions({ name: 'SuricataEngine' })

  const loading = ref(false)
  const dpdkLoading = ref(false)
  const status = ref<Api.Suricata.Status>()
  const hugepageCount = ref(1024)
  const allowUnsafe = ref(true)
  const form = reactive({
    capture_method: 'af-packet',
    mode: 'ids',
    capture_iface: '',
    block_iface: '',
    home_net: '192.168.1.0/24',
    affinity: {
      enabled: true,
      management: [] as number[],
      receive: [] as number[],
      worker: [] as number[]
    }
  })
  let timer: number | undefined
  let affinityReady = false
  let methodReady = false

  const phaseLabel = computed(() => {
    const map: Record<string, string> = {
      idle: '未运行',
      installing: '处理中',
      running: '运行中',
      error: '失败'
    }
    return map[status.value?.phase || ''] || status.value?.phase || '未知'
  })

  const phaseType = computed(() => {
    if (status.value?.phase === 'running') return 'success'
    if (status.value?.phase === 'error') return 'danger'
    if (status.value?.phase === 'installing') return 'warning'
    return 'info'
  })

  const dpdk = computed(() => status.value?.dpdk)
  const dpdkDevices = computed(() => dpdk.value?.devices || [])

  function cpuToNUMA(cpu: number): number {
    const nodes = status.value?.cpu?.numa_nodes || []
    for (const n of nodes) {
      if ((n.cpus || []).includes(cpu)) return n.id
    }
    return 0
  }

  const cpuOptionItems = computed(() =>
    (status.value?.cpu?.list || []).map((cpu) => ({
      value: cpu,
      label: `CPU ${cpu} (NUMA ${cpuToNUMA(cpu)})`
    }))
  )

  function effectiveNUMA(n?: number) {
    if (n == null || n < 0) return 0
    return n
  }

  function cpusForNUMA(numa: number): number[] {
    const nodes = status.value?.cpu?.numa_nodes || []
    const hit = nodes.find((n) => n.id === effectiveNUMA(numa))
    if (hit?.cpus?.length) return [...hit.cpus]
    return [...(status.value?.cpu?.list || [])]
  }

  const topologyRows = computed(() => {
    const ifaces = status.value?.interfaces || []
    if (ifaces.length) {
      return ifaces.map((item) => {
        const numaRaw = item.numa_node ?? -1
        const numaEff = effectiveNUMA(numaRaw)
        const cpus = item.cpus?.length ? item.cpus : cpusForNUMA(numaEff)
        return {
          name: item.name,
          pci: item.pci || '-',
          numaRaw,
          numaDisplay: numaRaw < 0 ? `${numaEff}*` : String(numaEff),
          numaHighlight: form.capture_iface === item.name || form.capture_iface === item.pci,
          cpusText: formatCores(cpus),
          addrsText: (item.addrs || []).join(', ') || '-',
          isCapture: form.capture_iface === item.name || form.capture_iface === item.pci,
          isBlock: form.block_iface === item.name || form.block_iface === item.pci
        }
      })
    }
    // DPDK-only view: PCI devices as topology rows
    return (dpdkDevices.value || []).map((d) => {
      const numaRaw = d.numa_node ?? -1
      const numaEff = effectiveNUMA(numaRaw)
      const cpus = d.cpus?.length ? d.cpus : cpusForNUMA(numaEff)
      return {
        name: d.kernel_if || d.pci,
        pci: d.pci,
        numaRaw,
        numaDisplay: numaRaw < 0 ? `${numaEff}*` : String(numaEff),
        numaHighlight: form.capture_iface === d.pci,
        cpusText: formatCores(cpus),
        addrsText: (d.addrs || []).join(', ') || '-',
        isCapture: form.capture_iface === d.pci,
        isBlock: form.block_iface === d.pci
      }
    })
  })

  const captureTopologyHint = computed(() => {
    const cap = form.capture_iface
    if (!cap) return ''
    const row = topologyRows.value.find((r) => r.isCapture)
    if (!row) return ''
    const note = row.numaRaw < 0 ? '（内核报 -1，按 node0 处理，常见于 virtio）' : ''
    return `当前采集口 ${row.name} → NUMA node ${row.numaDisplay}${note}，建议收包/工作核选：${row.cpusText}`
  })

  function ifaceLabel(item: Api.Suricata.InterfaceItem) {
    const addr = item.addrs?.length ? ` · ${item.addrs.join(', ')}` : ''
    const numa = ` · NUMA ${effectiveNUMA(item.numa_node)}${item.numa_node != null && item.numa_node < 0 ? '*' : ''}`
    const pci = item.pci ? ` · ${item.pci}` : ''
    return `${item.name}${pci}${numa}${addr}`
  }

  function pciLabel(item: Api.Suricata.PCIDevice) {
    const kif = item.kernel_if ? ` · ${item.kernel_if}` : ''
    const drv = item.driver ? ` · ${item.driver}` : ''
    const flag = item.bound_vfio ? ' · vfio' : ''
    const numa = ` · NUMA ${effectiveNUMA(item.numa_node)}${item.numa_node != null && item.numa_node < 0 ? '*' : ''}`
    return `${item.pci}${kif}${drv}${numa}${flag}`
  }

  function formatCores(list?: number[]) {
    if (!list?.length) return '-'
    return list.join(', ')
  }

  function applyPresetOnList(list: number[], kind: 'balanced' | 'all-worker' = 'balanced') {
    if (!list.length) return
    form.affinity.enabled = true
    form.affinity.management = [list[0]]
    form.affinity.receive = [list[0]]
    if (kind === 'all-worker') {
      form.affinity.worker = [...list]
      return
    }
    form.affinity.worker = list.length > 1 ? list.slice(1) : [list[0]]
  }

  function applyPreset(kind: 'balanced' | 'all-worker') {
    applyPresetOnList([...(status.value?.cpu?.list || [])], kind)
  }

  function applyPresetForNUMA(numa: number) {
    const list = cpusForNUMA(numa)
    if (!list.length) {
      ElMessage.warning('该 NUMA 节点没有可用 CPU')
      return
    }
    applyPresetOnList(list, 'balanced')
    ElMessage.success(`已按 NUMA node ${effectiveNUMA(numa)} 推荐绑核：${list.join(', ')}`)
  }

  function applyPresetForCapture() {
    const row = topologyRows.value.find((r) => r.isCapture)
    if (!row) {
      ElMessage.warning('请先选择采集口')
      return
    }
    applyPresetForNUMA(row.numaRaw)
  }

  async function refresh() {
    const data = await fetchSuricataStatus()
    status.value = data
    if (!methodReady && data.capture_method) {
      form.capture_method = data.capture_method
      methodReady = true
    }
    if (!form.capture_iface) {
      form.capture_iface = data.capture_iface || data.iface || ''
    }
    if (!form.block_iface && data.block_iface) form.block_iface = data.block_iface
    if (data.home_net) form.home_net = data.home_net
    if (data.mode) form.mode = data.mode
    if (!affinityReady && data.affinity) {
      form.affinity.enabled = !!data.affinity.enabled
      form.affinity.management = [...(data.affinity.management || [])]
      form.affinity.receive = [...(data.affinity.receive || [])]
      form.affinity.worker = [...(data.affinity.worker || [])]
      if (!form.affinity.management.length && data.cpu?.list?.length) {
        applyPreset('balanced')
      }
      affinityReady = true
    }
  }

  async function onStart() {
    if (!form.capture_iface) {
      ElMessage.warning(form.capture_method === 'dpdk' ? '请选择 DPDK 采集 PCI' : '请选择采集口')
      return
    }
    if (form.mode === 'ips' && !form.block_iface) {
      ElMessage.warning('IPS 模式请选择阻断口')
      return
    }
    if (form.mode === 'ips' && form.block_iface === form.capture_iface) {
      ElMessage.warning('阻断口不能和采集口相同')
      return
    }
    if (form.affinity.enabled) {
      if (
        !form.affinity.management.length ||
        !form.affinity.receive.length ||
        !form.affinity.worker.length
      ) {
        ElMessage.warning('启用绑核时，管理核 / 收包核 / 工作核都至少选 1 个')
        return
      }
    }
    loading.value = true
    try {
      await startSuricata({
        capture_iface: form.capture_iface,
        block_iface: form.mode === 'ips' ? form.block_iface : '',
        home_net: form.home_net,
        mode: form.mode,
        capture_method: form.capture_method,
        affinity: { ...form.affinity }
      })
      ElMessage.success('已开始启动')
      await refresh()
    } finally {
      loading.value = false
    }
  }

  async function onStop() {
    loading.value = true
    try {
      await stopSuricata()
      ElMessage.success('已停止')
      await refresh()
    } finally {
      loading.value = false
    }
  }

  async function onTest() {
    loading.value = true
    try {
      const data = await testSuricataTraffic()
      ElMessage.success(data?.detail || '测试流量已发出')
    } finally {
      loading.value = false
    }
  }

  async function onAllocHugepages() {
    dpdkLoading.value = true
    try {
      await allocateSuricataHugepages({ count_2m: hugepageCount.value })
      ElMessage.success('巨页已分配')
      await refresh()
    } catch (e: any) {
      ElMessage.error(e?.message || '分配失败')
    } finally {
      dpdkLoading.value = false
    }
  }

  async function onApplyGRUB() {
    try {
      await ElMessageBox.confirm(
        '将把巨页与 IOMMU 参数写入 /etc/default/grub 并执行 grub2-mkconfig。写入后必须重启主机才会进内核参数。确认继续？',
        '写入 GRUB',
        { type: 'warning', confirmButtonText: '写入', cancelButtonText: '取消' }
      )
    } catch {
      return
    }
    dpdkLoading.value = true
    try {
      await applySuricataGRUB({ hugepages_2m: hugepageCount.value, enable_iommu: true })
      ElMessage.success('GRUB 已写入，请安排重启')
      await refresh()
    } catch (e: any) {
      ElMessage.error(e?.message || '写入失败')
    } finally {
      dpdkLoading.value = false
    }
  }

  async function onBindPCI(pci: string, action: 'bind' | 'unbind') {
    if (action === 'bind') {
      try {
        await ElMessageBox.confirm(
          `将 ${pci} 从内核驱动解绑并交给 vfio-pci。若该口有业务 IP，会立刻断网。确认？`,
          '绑定 PCI',
          { type: 'warning' }
        )
      } catch {
        return
      }
    }
    dpdkLoading.value = true
    try {
      await bindSuricataPCI({
        pci,
        action,
        allow_unsafe_iommu: allowUnsafe.value
      })
      ElMessage.success(action === 'bind' ? '已绑到 vfio-pci' : '已解绑')
      await refresh()
    } catch (e: any) {
      ElMessage.error(e?.message || '操作失败')
    } finally {
      dpdkLoading.value = false
    }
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

<style scoped>
  .engine-page {
    min-height: var(--art-full-height);
    box-sizing: border-box;
  }

  .engine-card {
    overflow: visible;
  }

  .engine-card :deep(.el-card__body) {
    overflow: visible;
  }
</style>
