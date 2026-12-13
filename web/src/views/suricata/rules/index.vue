<template>
  <div class="art-full-height p-4">
    <ElCard shadow="never" class="mb-4">
      <template #header>
        <div class="flex items-center justify-between gap-3 flex-wrap">
          <div>
            <div class="text-lg font-semibold">规则管理</div>
            <div class="text-sm text-[var(--el-text-color-secondary)]">
              Emerging Threats Open · 支持动态导入本地/URL 规则
            </div>
          </div>
          <div class="flex gap-2">
            <ElButton @click="importVisible = true">导入规则</ElButton>
            <ElButton type="primary" :loading="updating" @click="onUpdate">更新规则集</ElButton>
          </div>
        </div>
      </template>

      <ElDescriptions :column="3" border class="mb-4">
        <ElDescriptionsItem label="规则文件">{{ summary?.file || '-' }}</ElDescriptionsItem>
        <ElDescriptionsItem label="大小">{{ summary?.count_hint || '-' }}</ElDescriptionsItem>
        <ElDescriptionsItem label="更新时间">{{ summary?.updated_at || '-' }}</ElDescriptionsItem>
      </ElDescriptions>

      <div class="font-medium mb-2">已导入规则包</div>
      <ElTable :data="imports" stripe class="mb-6" empty-text="还没有导入自定义规则">
        <ElTableColumn prop="name" label="名称" min-width="160" />
        <ElTableColumn label="规则行数" width="110">
          <template #default="{ row }">{{ row.lines }}</template>
        </ElTableColumn>
        <ElTableColumn label="大小" width="110">
          <template #default="{ row }">{{ formatSize(row.size_bytes) }}</template>
        </ElTableColumn>
        <ElTableColumn prop="updated_at" label="导入时间" min-width="180" />
        <ElTableColumn label="操作" width="100" fixed="right">
          <template #default="{ row }">
            <ElButton link type="danger" @click="onDeleteImport(row.name)">删除</ElButton>
          </template>
        </ElTableColumn>
      </ElTable>

      <div class="flex flex-wrap gap-2 mb-4">
        <ElInput
          v-model="query"
          clearable
          placeholder="搜索 SID / 名称 / classtype"
          style="width: 280px"
          @keyup.enter="onSearch"
        />
        <ElSelect v-model="enabledFilter" style="width: 140px" @change="onSearch">
          <ElOption label="全部状态" value="" />
          <ElOption label="仅启用" value="1" />
          <ElOption label="仅禁用" value="0" />
        </ElSelect>
        <ElButton type="primary" @click="onSearch">查询</ElButton>
      </div>

      <ElTable v-loading="loading" :data="list?.items || []" stripe height="calc(100vh - 560px)">
        <ElTableColumn prop="sid" label="SID" width="110" />
        <ElTableColumn prop="action" label="动作" width="90" />
        <ElTableColumn prop="msg" label="规则" min-width="280" show-overflow-tooltip />
        <ElTableColumn prop="classtype" label="分类" min-width="160" show-overflow-tooltip />
        <ElTableColumn label="状态" width="100">
          <template #default="{ row }">
            <ElTag :type="row.enabled ? 'success' : 'info'" size="small">
              {{ row.enabled ? '启用' : '禁用' }}
            </ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn label="操作" width="120" fixed="right">
          <template #default="{ row }">
            <ElButton link type="primary" @click="onToggle(row)">
              {{ row.enabled ? '禁用' : '启用' }}
            </ElButton>
          </template>
        </ElTableColumn>
      </ElTable>

      <div class="flex justify-end mt-4">
        <ElPagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          background
          layout="total, prev, pager, next"
          :total="list?.total || 0"
          @current-change="refreshList"
          @size-change="onSearch"
        />
      </div>
    </ElCard>

    <ElDialog v-model="importVisible" title="动态导入规则" width="640px" destroy-on-close>
      <ElTabs v-model="importTab">
        <ElTabPane label="粘贴 / 上传" name="paste">
          <ElForm label-position="top">
            <ElFormItem label="规则包名称">
              <ElInput v-model="importForm.name" placeholder="例如 local-custom" />
            </ElFormItem>
            <ElFormItem label="规则内容">
              <ElInput
                v-model="importForm.content"
                type="textarea"
                :rows="12"
                placeholder="粘贴 Suricata .rules 内容，需包含 sid"
              />
            </ElFormItem>
            <ElUpload
              :auto-upload="false"
              :show-file-list="false"
              accept=".rules,.txt"
              @change="onFileChange"
            >
              <ElButton>从文件读取</ElButton>
            </ElUpload>
          </ElForm>
        </ElTabPane>
        <ElTabPane label="URL 导入" name="url">
          <ElForm label-position="top">
            <ElFormItem label="规则包名称（可选）">
              <ElInput v-model="importForm.name" placeholder="默认取 URL 文件名" />
            </ElFormItem>
            <ElFormItem label="规则 URL">
              <ElInput v-model="importForm.url" placeholder="https://example.com/custom.rules" />
            </ElFormItem>
          </ElForm>
        </ElTabPane>
      </ElTabs>
      <template #footer>
        <ElButton @click="importVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="importing" @click="onImport">导入并热加载</ElButton>
      </template>
    </ElDialog>
  </div>
</template>

<script setup lang="ts">
  import { onMounted, reactive, ref } from 'vue'
  import { ElMessage, ElMessageBox } from 'element-plus'
  import type { UploadFile } from 'element-plus'
  import {
    deleteSuricataImport,
    fetchSuricataImports,
    fetchSuricataRuleList,
    fetchSuricataRules,
    importSuricataRules,
    importSuricataRulesURL,
    toggleSuricataRule,
    updateSuricataRules
  } from '@/api/suricata'

  defineOptions({ name: 'SuricataRules' })

  const loading = ref(false)
  const updating = ref(false)
  const importing = ref(false)
  const importVisible = ref(false)
  const importTab = ref('paste')
  const summary = ref<Api.Suricata.RuleSummary>()
  const list = ref<Api.Suricata.RuleListResult>()
  const imports = ref<Api.Suricata.ImportedRuleFile[]>([])
  const query = ref('')
  const enabledFilter = ref('')
  const page = ref(1)
  const pageSize = ref(50)
  const importForm = reactive({ name: '', content: '', url: '' })

  function formatSize(n: number) {
    if (!n) return '0 B'
    if (n < 1024) return `${n} B`
    return `${(n / 1024).toFixed(1)} KB`
  }

  async function refreshSummary() {
    summary.value = await fetchSuricataRules()
  }

  async function refreshImports() {
    const data = await fetchSuricataImports()
    imports.value = data.items || []
  }

  async function refreshList() {
    loading.value = true
    try {
      list.value = await fetchSuricataRuleList({
        q: query.value.trim() || undefined,
        page: page.value,
        page_size: pageSize.value,
        enabled: enabledFilter.value || undefined
      })
    } finally {
      loading.value = false
    }
  }

  function onSearch() {
    page.value = 1
    refreshList()
  }

  async function onUpdate() {
    updating.value = true
    try {
      await updateSuricataRules()
      ElMessage.success('规则更新已开始')
      await refreshSummary()
      await refreshList()
    } finally {
      updating.value = false
    }
  }

  async function onToggle(row: Api.Suricata.RuleItem) {
    await toggleSuricataRule({ sid: row.sid, enabled: !row.enabled })
    ElMessage.success(row.enabled ? '已禁用' : '已启用')
    await refreshList()
  }

  function onFileChange(file: UploadFile) {
    const raw = file.raw
    if (!raw) return
    const reader = new FileReader()
    reader.onload = () => {
      importForm.content = String(reader.result || '')
      if (!importForm.name && file.name) {
        importForm.name = file.name.replace(/\.rules$/i, '').replace(/\.txt$/i, '')
      }
      importTab.value = 'paste'
    }
    reader.readAsText(raw)
  }

  async function onImport() {
    importing.value = true
    try {
      if (importTab.value === 'url') {
        if (!importForm.url.trim()) {
          ElMessage.warning('请填写规则 URL')
          return
        }
        await importSuricataRulesURL({
          name: importForm.name.trim() || undefined,
          url: importForm.url.trim()
        })
      } else {
        if (!importForm.content.trim()) {
          ElMessage.warning('请粘贴规则内容或选择文件')
          return
        }
        await importSuricataRules({
          name: importForm.name.trim() || 'local-custom',
          content: importForm.content
        })
      }
      ElMessage.success('规则已导入')
      importVisible.value = false
      importForm.name = ''
      importForm.content = ''
      importForm.url = ''
      await refreshImports()
      await refreshList()
    } finally {
      importing.value = false
    }
  }

  async function onDeleteImport(name: string) {
    await ElMessageBox.confirm(`确定删除导入规则包「${name}」？`, '删除确认', { type: 'warning' })
    await deleteSuricataImport(name)
    ElMessage.success('已删除')
    await refreshImports()
  }

  onMounted(async () => {
    await refreshSummary()
    await refreshImports()
    await refreshList()
  })
</script>
