import request from '@/utils/http'

export function fetchSuricataStatus() {
  return request.get<Api.Suricata.Status>({ url: '/api/suricata/status' })
}

export function fetchSuricataAlerts() {
  return request.get<{ alerts: Api.Suricata.Alert[] }>({ url: '/api/suricata/alerts' })
}

export function fetchSuricataRules() {
  return request.get<Api.Suricata.RuleSummary>({ url: '/api/suricata/rules' })
}

export function fetchSuricataRuleList(params: {
  q?: string
  page?: number
  page_size?: number
  enabled?: string
}) {
  return request.get<Api.Suricata.RuleListResult>({
    url: '/api/suricata/rules/list',
    params
  })
}

export function fetchSuricataImports() {
  return request.get<{ items: Api.Suricata.ImportedRuleFile[] }>({
    url: '/api/suricata/rules/imports'
  })
}

export function importSuricataRules(params: { name: string; content: string }) {
  return request.post<Api.Suricata.ImportedRuleFile>({
    url: '/api/suricata/rules/import',
    params
  })
}

export function importSuricataRulesURL(params: { name?: string; url: string }) {
  return request.post<Api.Suricata.ImportedRuleFile>({
    url: '/api/suricata/rules/import-url',
    params
  })
}

export function deleteSuricataImport(name: string) {
  return request.del({ url: `/api/suricata/rules/imports/${encodeURIComponent(name)}` })
}

export function fetchSuricataOverview() {
  return request.get<Api.Suricata.OverviewStats>({ url: '/api/suricata/overview' })
}

export function fetchSuricataLogs(lines = 200) {
  return request.get<Api.Suricata.LogsResult>({
    url: '/api/suricata/logs',
    params: { lines }
  })
}

export function startSuricata(params: Api.Suricata.StartRequest) {
  return request.post({ url: '/api/suricata/start', params })
}

export function stopSuricata() {
  return request.post({ url: '/api/suricata/stop', params: {} })
}

export function updateSuricataRules() {
  return request.post({ url: '/api/suricata/rules/update', params: {} })
}

export function toggleSuricataRule(params: Api.Suricata.RuleToggleRequest) {
  return request.post({ url: '/api/suricata/rules/toggle', params })
}

export function triageAlert(params: Api.Suricata.TriageRequest) {
  return request.post({ url: '/api/suricata/triage', params })
}

export function testSuricataTraffic() {
  return request.post<{ detail?: string }>({ url: '/api/suricata/test', params: {} })
}

export function fetchSuricataDPDK() {
  return request.get<Api.Suricata.DPDKStatus>({ url: '/api/suricata/dpdk' })
}

export function allocateSuricataHugepages(params: { count_2m?: number }) {
  return request.post<Api.Suricata.DPDKStatus>({
    url: '/api/suricata/dpdk/hugepages',
    params
  })
}

export function applySuricataGRUB(params: { hugepages_2m?: number; enable_iommu?: boolean }) {
  return request.post<Api.Suricata.DPDKStatus['grub']>({
    url: '/api/suricata/dpdk/grub',
    params
  })
}

export function bindSuricataPCI(params: {
  pci: string
  action: 'bind' | 'unbind'
  allow_unsafe_iommu?: boolean
}) {
  return request.post<Api.Suricata.DPDKStatus>({
    url: '/api/suricata/dpdk/pci',
    params
  })
}
