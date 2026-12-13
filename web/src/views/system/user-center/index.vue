<!-- 个人中心页面 -->
<template>
  <div class="w-full h-full p-4">
    <div class="art-card-sm max-w-3xl p-6">
      <div class="flex items-center gap-4 mb-6">
        <img class="w-16 h-16 rounded-full object-cover" src="@imgs/user/avatar.webp" alt="avatar" />
        <div>
          <h2 class="text-xl font-medium">{{ userInfo.userName || '管理员' }}</h2>
          <p class="mt-1 text-sm text-g-600">{{ userInfo.email || '-' }}</p>
          <p class="mt-1 text-xs text-g-500">Suricata Console 本地账号</p>
        </div>
      </div>

      <ElDescriptions :column="1" border>
        <ElDescriptionsItem label="用户名">{{ userInfo.userName || '-' }}</ElDescriptionsItem>
        <ElDescriptionsItem label="邮箱">{{ userInfo.email || '-' }}</ElDescriptionsItem>
        <ElDescriptionsItem label="角色">
          {{ (userInfo.roles || []).join(', ') || '超级管理员' }}
        </ElDescriptionsItem>
      </ElDescriptions>

      <div class="mt-5 text-sm text-g-600">
        当前为演示登录态，账号密码任意可用。如需改密或接入真实用户体系，可后续对接认证服务。
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
  import { useUserStore } from '@/store/modules/user'

  defineOptions({ name: 'UserCenter' })

  const userStore = useUserStore()
  const userInfo = computed(() => userStore.getUserInfo)
</script>
