/**
 * API 接口类型定义模块
 *
 * 提供所有后端接口的类型定义
 *
 * ## 主要功能
 *
 * - 通用类型（分页参数、响应结构等）
 * - 认证类型（登录、用户信息等）
 * - 系统管理类型（用户、角色等）
 * - 全局命名空间声明
 *
 * ## 使用场景
 *
 * - API 请求参数类型约束
 * - API 响应数据类型定义
 * - 接口文档类型同步
 *
 * ## 注意事项
 *
 * - 在 .vue 文件使用需要在 eslint.config.mjs 中配置 globals: { Api: 'readonly' }
 * - 使用全局命名空间，无需导入即可使用
 *
 * ## 使用方式
 *
 * ```typescript
 * const params: Api.Auth.LoginParams = { userName: 'admin', password: '123456' }
 * const response: Api.Auth.UserInfo = await fetchUserInfo()
 * ```
 *
 * @module types/api/api
 * @author Art Design Pro Team
 */

declare namespace Api {
  /** 通用类型 */
  namespace Common {
    /** 分页参数 */
    interface PaginationParams {
      /** 当前页码 */
      current: number
      /** 每页条数 */
      size: number
      /** 总条数 */
      total: number
    }

    /** 通用搜索参数 */
    type CommonSearchParams = Pick<PaginationParams, 'current' | 'size'>

    /** 分页响应基础结构 */
    interface PaginatedResponse<T = any> {
      records: T[]
      current: number
      size: number
      total: number
    }

    /** 启用状态 */
    type EnableStatus = '1' | '2'
  }

  /** 认证类型 */
  namespace Auth {
    /** 登录参数 */
    interface LoginParams {
      userName: string
      password: string
    }

    /** 登录响应 */
    interface LoginResponse {
      token: string
      refreshToken: string
    }

    /** 用户信息 */
    interface UserInfo {
      buttons: string[]
      roles: string[]
      userId: number
      userName: string
      email: string
      avatar?: string
    }
  }

  /** 系统管理类型 */
  namespace SystemManage {
    /** 用户列表 */
    type UserList = Api.Common.PaginatedResponse<UserListItem>

    /** 用户列表项 */
    interface UserListItem {
      id: number
      avatar: string
      status: string
      userName: string
      userGender: string
      nickName: string
      userPhone: string
      userEmail: string
      userRoles: string[]
      createBy: string
      createTime: string
      updateBy: string
      updateTime: string
    }

    /** 用户搜索参数 */
    type UserSearchParams = Partial<
      Pick<UserListItem, 'id' | 'userName' | 'userGender' | 'userPhone' | 'userEmail' | 'status'> &
        Api.Common.CommonSearchParams
    >

    /** 角色列表 */
    type RoleList = Api.Common.PaginatedResponse<RoleListItem>

    /** 角色列表项 */
    interface RoleListItem {
      roleId: number
      roleName: string
      roleCode: string
      description: string
      enabled: boolean
      createTime: string
    }

    /** 角色搜索参数 */
    type RoleSearchParams = Partial<
      Pick<RoleListItem, 'roleId' | 'roleName' | 'roleCode' | 'description' | 'enabled'> &
        Api.Common.CommonSearchParams & {
          startTime: string | null
          endTime: string | null
        }
    >
  }

  /** Suricata 管控 */
  namespace Suricata {
    interface InterfaceItem {
      name: string
      state: string
      addrs: string[]
      pci?: string
      numa_node?: number
      cpus?: number[]
      reason?: string
    }

    interface AffinityConfig {
      enabled: boolean
      management: number[]
      receive: number[]
      worker: number[]
    }

    interface NUMANodeInfo {
      id: number
      cpus: number[]
      mem_total?: string
    }

    interface HostCPU {
      count: number
      list: number[]
      numa_nodes?: NUMANodeInfo[]
    }

    interface Status {
      phase: string
      step: string
      error?: string
      iface: string
      capture_iface: string
      block_iface?: string
      home_net: string
      mode: string
      capture_method?: string
      container: string
      rules?: string
      interfaces: InterfaceItem[]
      log_tail?: string
      cpu: HostCPU
      affinity: AffinityConfig
      dpdk?: DPDKStatus
    }

    interface DPDKStatus {
      image_support: boolean
      hugepages: {
        size_kb: number
        total: number
        free: number
        total_2m: number
        free_2m: number
        total_1g: number
        free_1g: number
        mounted: boolean
        mount_path?: string
      }
      iommu: {
        enabled_in_cmdline: boolean
        vendor_hint: string
        group_count: number
        unsafe_noiommu: boolean
      }
      vfio: {
        module_loaded: boolean
        pci_loaded: boolean
        dev_exists: boolean
      }
      devices: PCIDevice[]
      grub: {
        current_cmdline: string
        grub_file: string
        grub_cmdline: string
        proposed_extra: string
        applied: boolean
        needs_reboot: boolean
      }
      ready: boolean
      blocking?: string[]
      warnings?: string[]
      reboot_required?: boolean
    }

    interface PCIDevice {
      pci: string
      vendor: string
      device: string
      driver: string
      kernel_if?: string
      addrs?: string[]
      numa_node?: number
      cpus?: number[]
      iommu_group?: string
      bound_vfio: boolean
      is_virtio: boolean
      note?: string
    }

    interface ImportedRuleFile {
      name: string
      size_bytes: number
      updated_at: string
      lines: number
    }

    interface Alert {
      id: string
      time: string
      src: string
      sport?: string | number
      dst: string
      dport?: string | number
      proto: string
      signature: string
      sid?: number
      severity: number
      category: string
      action?: string
      note?: string
    }

    interface RuleSummary {
      file: string
      size_bytes: number
      updated_at?: string
      count_hint?: string
    }

    interface TrafficPoint {
      time: string
      alerts: number
    }

    interface TopSignature {
      sid: number
      signature: string
      count: number
    }

    interface OverviewStats {
      phase: string
      container: string
      mode: string
      total: number
      open: number
      fp: number
      handled: number
      high: number
      medium: number
      low: number
      timeline: TrafficPoint[]
      top_rules: TopSignature[]
      rules?: string
      iface?: string
      home_net?: string
    }

    interface RuleItem {
      sid: number
      msg: string
      classtype?: string
      action: string
      enabled: boolean
      raw?: string
    }

    interface RuleListResult {
      total: number
      page: number
      page_size: number
      disabled: number
      items: RuleItem[]
    }

    interface LogsResult {
      source: string
      text: string
    }

    interface StartRequest {
      iface?: string
      capture_iface: string
      block_iface?: string
      home_net: string
      mode?: string
      capture_method?: string
      affinity?: AffinityConfig
    }

    interface TriageRequest {
      id: string
      action: string
      note?: string
    }

    interface RuleToggleRequest {
      sid: number
      enabled: boolean
    }
  }
}
