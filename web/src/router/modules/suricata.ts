import { AppRouteRecord } from '@/types/router'

export const suricataRoutes: AppRouteRecord = {
  name: 'Suricata',
  path: '/suricata',
  component: '/index/index',
  meta: {
    title: 'Suricata',
    icon: 'ri:shield-flash-line',
    roles: ['R_SUPER', 'R_ADMIN']
  },
  children: [
    {
      path: 'overview',
      name: 'SuricataOverview',
      component: '/suricata/overview',
      meta: {
        title: '概览',
        icon: 'ri:dashboard-line',
        keepAlive: false,
        fixedTab: true
      }
    },
    {
      path: 'engine',
      name: 'SuricataEngine',
      component: '/suricata/engine',
      meta: {
        title: '引擎',
        icon: 'ri:cpu-line',
        keepAlive: false
      }
    },
    {
      path: 'alerts',
      name: 'SuricataAlerts',
      component: '/suricata/alerts',
      meta: {
        title: '告警研判',
        icon: 'ri:alarm-warning-line',
        keepAlive: false
      }
    },
    {
      path: 'rules',
      name: 'SuricataRules',
      component: '/suricata/rules',
      meta: {
        title: '规则',
        icon: 'ri:file-list-3-line',
        keepAlive: false
      }
    },
    {
      path: 'logs',
      name: 'SuricataLogs',
      component: '/suricata/logs',
      meta: {
        title: '日志',
        icon: 'ri:terminal-box-line',
        keepAlive: false
      }
    }
  ]
}
