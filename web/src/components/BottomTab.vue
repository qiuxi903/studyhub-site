<script setup>
import { useRoute } from 'vue-router'
import AppIcon from './AppIcon.vue'

const route = useRoute()

const tabs = [
  { key: 'study', label: '学习', icon: 'tabVideo', to: '/' },
  { key: 'quiz', label: '题库', icon: 'tabQuiz', to: '/quiz' },
  { key: 'course', label: '课程', icon: 'tabCourse', to: '/courses' },
  { key: 'vip', label: 'VIP', icon: 'tabVip', to: '/vip', badge: '送VIP' },
  { key: 'library', label: '资料', icon: 'tabLibrary', to: '/library' },
  { key: 'me', label: '我的', icon: 'tabMe', to: '/me' },
]

function isActive(tab) {
  if (tab.to === '/') return route.path === '/'
  return route.path === tab.to || route.path.startsWith(tab.to + '/')
}
</script>

<template>
  <nav class="tabbar" aria-label="底部导航">
    <router-link
      v-for="tab in tabs"
      :key="tab.key"
      :to="tab.to"
      class="tab-item"
      :class="{ active: isActive(tab), vip: tab.key === 'vip' }"
    >
      <span class="tab-icon-wrap">
        <AppIcon :name="tab.icon" :size="28" :stroke-width="1.9" />
        <span v-if="tab.badge" class="tab-badge">{{ tab.badge }}</span>
      </span>
      <span class="tab-label">{{ tab.label }}</span>
    </router-link>
  </nav>
</template>
