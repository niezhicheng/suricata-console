/**
 * 快速入口配置
 */
import type { FastEnterConfig } from '@/types/config'

const fastEnterConfig: FastEnterConfig = {
  minWidth: 1200,
  applications: [
    {
      name: '概览',
      description: '告警趋势与实例状态',
      icon: 'ri:dashboard-line',
      iconColor: '#5D87FF',
      enabled: true,
      order: 1,
      routeName: 'SuricataOverview'
    },
    {
      name: '引擎',
      description: '采集口 / 阻断口 / 绑核',
      icon: 'ri:cpu-line',
      iconColor: '#13DEB9',
      enabled: true,
      order: 2,
      routeName: 'SuricataEngine'
    },
    {
      name: '告警研判',
      description: '告警列表与研判',
      icon: 'ri:alarm-warning-line',
      iconColor: '#FFAE1F',
      enabled: true,
      order: 3,
      routeName: 'SuricataAlerts'
    },
    {
      name: '规则',
      description: '规则更新与导入',
      icon: 'ri:file-list-3-line',
      iconColor: '#FA896B',
      enabled: true,
      order: 4,
      routeName: 'SuricataRules'
    }
  ],
  quickLinks: [
    { name: '日志', routeName: 'SuricataLogs', order: 1 },
    { name: '概览', routeName: 'SuricataOverview', order: 2 }
  ]
}

export default Object.freeze(fastEnterConfig)
