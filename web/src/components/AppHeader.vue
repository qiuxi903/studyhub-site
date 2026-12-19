<script setup>
import { computed, onMounted, onBeforeUnmount, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { state, pushSearchHistory, refreshUnread } from '../store'
import AppIcon from './AppIcon.vue'
import AnnouncementBar from './AnnouncementBar.vue'

const route = useRoute()
const router = useRouter()
const scrolled = ref(false)
const q = ref('')

const navItems = computed(() => state.nav)

function isActive(item) {
  if (item.to === '/') return route.path === '/'
  return route.path === item.to || route.path.startsWith(item.to + '/')
}

function doSearch() {
  const kw = q.value.trim()
  if (!kw) {
    router.push('/search')
    return
  }
  pushSearchHistory(kw)
  router.push({ path: '/search', query: { q: kw } })
}

function onScroll() {
  scrolled.value = window.scrollY > 8
}

// 回到页面时刷新未读消息
function onVisible() {
  if (!document.hidden) refreshUnread(true)
}

onMounted(() => {
  window.addEventListener('scroll', onScroll, { passive: true })
  document.addEventListener('visibilitychange', onVisible)
  onScroll()
})
onBeforeUnmount(() => {
  window.removeEventListener('scroll', onScroll)
  document.removeEventListener('visibilitychange', onVisible)
})
</script>

<template>
  <header class="site-header" :class="{ 'is-scrolled': scrolled }">
    <div class="header-inner container-wide">
      <div class="brand-row">
        <router-link to="/" class="brand" aria-label="非正常学习 首页">
          <span class="brand-logo"><AppIcon name="book" :size="18" /></span>
          <span class="brand-name">{{ state.site.name }}</span>
        </router-link>
        <div class="header-actions">
          <router-link v-if="state.user" to="/messages" class="icon-btn bell-btn" aria-label="消息中心">
            <AppIcon name="bell" :size="21" />
            <span v-if="state.unread" class="bell-badge">{{ state.unread > 99 ? '99+' : state.unread }}</span>
          </router-link>
          <router-link to="/search" class="icon-btn" aria-label="搜索">
            <AppIcon name="search" :size="20" />
          </router-link>
          <router-link :to="state.user ? '/me' : '/login'" class="user-chip" :aria-label="state.user ? '我的' : '登录'">
            <span v-if="state.user" class="avatar" :style="{ background: state.user.avatarColor || '#5b8cff' }">
              <AppIcon :name="state.user.avatarIcon || 'user'" :size="15" :stroke-width="2" />
            </span>
            <AppIcon v-else name="user" :size="21" />
            <span class="user-chip-text">{{ state.user ? state.user.nickname : '登录' }}</span>
          </router-link>
        </div>
      </div>

      <nav class="nav-pills" aria-label="频道导航">
        <router-link v-for="item in navItems" :key="item.key" :to="item.to" class="nav-pill" :class="{ active: isActive(item) }">
          {{ item.label }}
        </router-link>
      </nav>

      <form class="desktop-search" role="search" @submit.prevent="doSearch">
        <AppIcon name="search" :size="16" />
        <input v-model="q" type="search" placeholder="搜索知识点、题目、资料…" aria-label="搜索" />
        <button type="submit" class="btn btn-primary btn-sm">搜索</button>
      </form>

      <div class="header-actions desktop-only-actions" style="display: none"></div>
    </div>

    <AnnouncementBar />
    <div v-if="state.siteInfo && state.siteInfo.maintenance" class="admin-mode-banner">
      <AppIcon name="settings" :size="14" /> 维护模式已开启，当前只有管理员可以访问站点
      <router-link to="/admin/settings" style="margin-left: auto; font-weight: 700; color: #c3d3ff">去设置</router-link>
    </div>
  </header>
</template>

<style scoped>
/* 桌面端把用户 chip 放到最右侧 */
@media (min-width: 901px) {
  .brand-row {
    display: contents;
  }
  .brand-row .icon-btn:not(.bell-btn) {
    display: none;
  }
  .brand-row .header-actions {
    order: 10;
  }
  .nav-pills {
    order: 2;
  }
  .desktop-search {
    order: 3;
  }
}
.bell-btn {
  position: relative;
}
.bell-badge {
  position: absolute;
  top: 2px;
  right: 0;
  min-width: 16px;
  height: 16px;
  padding: 0 4px;
  border-radius: 999px;
  background: var(--accent-2);
  color: #fff;
  font-size: 10.5px;
  font-weight: 800;
  line-height: 16px;
  text-align: center;
  border: 2px solid var(--bg);
  box-sizing: content-box;
}
</style>
