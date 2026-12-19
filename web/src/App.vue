<script setup>
import { onMounted } from 'vue'
import { state, loadHome } from './store'
import AppHeader from './components/AppHeader.vue'
import BottomTab from './components/BottomTab.vue'
import AppBar from './components/AppBar.vue'
import BackTop from './components/BackTop.vue'
import AnnouncementPopup from './components/AnnouncementPopup.vue'
import UpdateReminder from './components/UpdateReminder.vue'
import OnboardingSteps from './components/OnboardingSteps.vue'
import AppIcon from './components/AppIcon.vue'

onMounted(() => {
  loadHome().catch(() => {})
})

function reload() {
  location.reload()
}

// 注册第 2 步（年级 / 在学 / 想学）：完成或跳过后关闭
function closeOobe() {
  state.oobeOpen = false
}
</script>

<template>
  <!-- 维护模式：非管理员看到维护页 -->
  <div v-if="state.maintenance && !state.isAdmin" class="maintenance-screen">
    <div class="maintenance-card">
      <span class="maintenance-icon"><AppIcon name="settings" :size="30" /></span>
      <h1>{{ state.site.name }} 正在维护</h1>
      <p>{{ state.maintenance }}</p>
      <p class="maintenance-sub">给你带来的不便敬请谅解，维护结束后会自动恢复。</p>
      <button class="btn btn-primary" type="button" @click="reload">
        <AppIcon name="retry" :size="16" /> 重新加载
      </button>
    </div>
  </div>

  <template v-else>
    <AppHeader />
    <main class="app-main" :class="{ 'is-admin': $route.meta && $route.meta.admin }">
      <router-view v-slot="{ Component }">
        <component :is="Component" :key="$route.fullPath" />
      </router-view>
    </main>

    <footer class="site-footer">
      <div class="container footer-inner">
        <div>
          <strong style="color: #fff">{{ state.site.name }}</strong> · {{ state.site.slogan }}
          <span style="margin-left: 10px; color: var(--dim)">© 2026 {{ state.site.icp }}</span>
        </div>
        <div class="footer-links">
          <router-link to="/">首页</router-link>
          <router-link to="/courses">课程</router-link>
          <router-link to="/quiz">题库</router-link>
          <router-link to="/library">资料</router-link>
          <router-link to="/tools">学科工具</router-link>
          <router-link to="/vip">VIP</router-link>
          <router-link to="/app" class="footer-app-link">下载 APP</router-link>
          <router-link to="/about">关于本站</router-link>
        </div>
      </div>
    </footer>

    <BottomTab />
    <AppBar v-if="!state.isApp" />
    <BackTop />

    <AnnouncementPopup />
    <UpdateReminder />

    <!-- 注册第 2 步：OOBE 弹层。注册成功后不管在哪个页面（包括「我的」里的登录卡片）都会盖在页面上出现 -->
    <div v-if="state.oobeOpen && state.user" class="oobe-overlay" role="dialog" aria-modal="true" aria-label="完善学习信息">
      <div class="welcome-card oobe-card">
        <div class="welcome-head">
          <span class="welcome-logo"><AppIcon name="cap" :size="22" /></span>
          <div>
            <span class="auth-step">注册第 2 步</span>
            <h1>完善学习信息</h1>
            <p>选择年级与科目，之后可以随时在「我的 → 学习偏好」里修改。</p>
          </div>
        </div>
        <OnboardingSteps :initial="state.user" @done="closeOobe" @skip="closeOobe" />
      </div>
    </div>

    <!-- 网页版新版本：刷新即可使用 -->
    <transition name="fade">
      <button v-if="state.webUpdated" class="web-update-bar" type="button" @click="reload">
        <AppIcon name="retry" :size="15" />
        <span>网站已更新到新版本</span>
        <b>点击刷新</b>
        <span class="web-update-close" aria-label="稍后再说" @click.stop="state.webUpdated = false"><AppIcon name="close" :size="14" /></span>
      </button>
    </transition>

    <div class="toasts">
      <transition-group name="toast">
        <div v-for="t in state.toasts" :key="t.id" class="toast" :class="'toast-' + t.type">{{ t.message }}</div>
      </transition-group>
    </div>
  </template>
</template>
