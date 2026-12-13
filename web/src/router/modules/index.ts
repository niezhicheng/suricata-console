import { AppRouteRecord } from '@/types/router'
import { accountRoutes } from './account'
import { suricataRoutes } from './suricata'

/**
 * Suricata 业务菜单 + 隐藏账号路由
 */
export const routeModules: AppRouteRecord[] = [suricataRoutes, accountRoutes]
