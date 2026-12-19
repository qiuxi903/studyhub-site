<script setup>
import { state, dismissAppBar, toast } from '../store'
import AppIcon from './AppIcon.vue'

async function install() {
  const evt = state.installEvent
  if (evt && typeof evt.prompt === 'function') {
    try {
      evt.prompt()
      const choice = await evt.userChoice
      if (choice && choice.outcome === 'accepted') {
        toast('已添加到桌面', 'ok')
      }
      state.installEvent = null
    } catch {
      toast('安装被取消，可稍后重试')
    }
  } else {
    toast('请点击浏览器菜单，选择「添加到主屏幕 / 添加到桌面」')
  }
}

function close() {
  dismissAppBar()
}
</script>

<template>
  <transition name="slide-up">
    <div v-if="!state.appbarClosed" class="appbar" role="region" aria-label="安装应用">
      <button class="appbar-item" type="button" @click="install">
        <AppIcon name="plus" :size="15" />
        添加到桌面
      </button>
      <span class="appbar-divider"></span>
      <router-link to="/app" class="appbar-item">
        <span class="appbar-appicon"><AppIcon name="book" :size="12" /></span>
        下载APP
      </router-link>
      <span class="appbar-divider"></span>
      <button class="appbar-item appbar-close" type="button" @click="close">关闭</button>
    </div>
  </transition>
</template>

<style scoped>
.slide-up-enter-active,
.slide-up-leave-active {
  transition: all 0.25s ease;
}
.slide-up-enter-from,
.slide-up-leave-to {
  opacity: 0;
  transform: translate(-50%, 16px);
}
</style>
