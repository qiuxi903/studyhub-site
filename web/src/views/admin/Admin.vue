<script setup>
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { state } from '../../store'
import AppIcon from '../../components/AppIcon.vue'

// 管理后台外壳：左侧导航（手机端为顶部横向标签）+ 子路由内容。非管理员不可进入。
const route = useRoute()
const router = useRouter()

const nav = [
  { to: '/admin', key: 'admin-dashboard', label: '概览', icon: 'layout', exact: true },
  { to: '/admin/users', key: 'admin-users', label: '用户', icon: 'users' },
  { to: '/admin/content/subjects', key: 'admin-content', label: '内容', icon: 'book' },
  { to: '/admin/comments', key: 'admin-comments', label: '评论', icon: 'comment' },
  { to: '/admin/notices', key: 'admin-notices', label: '公告与消息', icon: 'megaphone' },
  { to: '/admin/feedback', key: 'admin-feedback', label: '反馈与举报', icon: 'flag' },
  { to: '/admin/settings', key: 'admin-settings', label: '站点设置', icon: 'settings' },
  { to: '/admin/logs', key: 'admin-logs', label: '日志', icon: 'history' },
]

const allowed = computed(() => state.userLoaded && state.isAdmin)
const title = computed(() => (route.meta && route.meta.title) || '管理后台')

// 一个导航项可能对应多个子路由（如用户列表 / 用户详情）
const groups = { 'admin-users': ['admin-users', 'admin-user'], 'admin-content': ['admin-content'] }

function isActive(item) {
  if (item.exact) return route.path === item.to
  return (groups[item.key] || [item.key]).includes(route.name)
}
</script>

<template>
  <div class="admin-shell">
    <div v-if="!state.userLoaded" class="page-loading" style="min-height: 60vh"><span class="spinner"></span></div>

    <div v-else-if="!allowed" class="container">
      <div class="empty-state panel" style="margin-top: 40px">
        <div class="empty-icon"><AppIcon name="lock" :size="30" /></div>
        <div class="empty-title">管理后台仅管理员可访问</div>
        <p class="muted-text">
          <template v-if="state.user">当前账号（{{ state.user.nickname }}）没有管理权限。</template>
          <template v-else>请先登录管理员账号。</template>
        </p>
        <div style="display: flex; gap: 10px">
          <router-link v-if="!state.user" :to="{ path: '/login', query: { redirect: '/admin' } }" class="btn btn-primary">去登录</router-link>
          <router-link to="/" class="btn btn-ghost">返回首页</router-link>
        </div>
      </div>
    </div>

    <div v-else class="admin-layout">
      <aside class="admin-side">
        <router-link to="/admin" class="admin-brand">
          <span class="admin-brand-logo"><AppIcon name="shield" :size="18" /></span>
          <span class="admin-brand-text">管理后台</span>
        </router-link>
        <nav class="admin-nav" aria-label="后台导航">
          <router-link v-for="item in nav" :key="item.key" :to="item.to" class="admin-nav-item" :class="{ active: isActive(item) }">
            <AppIcon :name="item.icon" :size="17" /> {{ item.label }}
          </router-link>
        </nav>
        <div class="admin-side-foot">
          <router-link to="/" class="admin-nav-item"><AppIcon name="home" :size="17" /> 返回网站</router-link>
        </div>
      </aside>

      <main class="admin-main">
        <div class="admin-topbar">
          <h1 class="admin-title">{{ title }}</h1>
          <div class="admin-topbar-right">
            <span v-if="state.user" class="admin-me">
              <span class="avatar" :style="{ background: state.user.avatarColor || '#5b8cff' }"><AppIcon :name="state.user.avatarIcon || 'user'" :size="13" :stroke-width="2" /></span>
              {{ state.user.nickname }}
            </span>
          </div>
        </div>
        <router-view />
      </main>
    </div>
  </div>
</template>
