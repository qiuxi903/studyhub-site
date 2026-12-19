<script setup>
import { computed, onMounted, ref } from 'vue'
import { api } from '../api'
import { state } from '../store'
import AppIcon from '../components/AppIcon.vue'

const info = ref(null)
const loading = ref(true)
const error = ref('')
const isStandalone = ref(false)

const features = computed(
  () =>
    info.value?.features || [
      'WebView 封装本站，桌面图标启动即学',
      'APP 模式自动隐藏网页专用悬浮条',
      '资料下载直接保存到手机「下载」目录',
    ]
)
const changelog = computed(() => info.value?.changelog || [])

async function load() {
  loading.value = true
  error.value = ''
  try {
    info.value = await api('/app/info')
  } catch (e) {
    error.value = e.message || '加载失败'
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  isStandalone.value = window.matchMedia('(display-mode: standalone)').matches || window.navigator.standalone === true
  load()
})
</script>

<template>
  <div class="page">
    <div class="container">
      <router-link to="/" class="back-link"><AppIcon name="chevronLeft" :size="16" /> 返回首页</router-link>

      <div v-if="loading" class="page-loading"><span class="spinner"></span></div>

      <div v-else-if="error" class="empty-state">
        <div class="empty-icon"><AppIcon name="wifi" :size="28" /></div>
        <div class="empty-title">{{ error }}</div>
        <button class="btn btn-primary" type="button" @click="load">重试</button>
      </div>

      <template v-else-if="info">
        <div v-if="state.isApp" class="in-app-notice">
          <AppIcon name="checkCircle" :size="18" style="color: #5eead4; flex-shrink: 0" />
          <span>你当前正在使用「非正常学习」APP 内嵌模式，已自动隐藏「添加到桌面 / 下载APP / 关闭」等网页专用按钮。</span>
        </div>

        <section class="app-hero">
          <div>
            <span class="page-kicker"><AppIcon name="phone" :size="13" /> Android 客户端</span>
            <h1>非正常学习 <em>APP</em></h1>
            <p>APP 直连本站正式服务器，打开即进入首页；已针对 APP 模式隐藏网页专用的悬浮弹窗按钮，保留视频播放、题库、资料下载、VIP 领取等全部功能。</p>
            <div class="app-meta-row">
              <span class="app-meta">版本 {{ info.version }}</span>
              <span class="app-meta">大小 {{ info.size }}</span>
              <span class="app-meta">更新于 {{ info.updated }}</span>
              <span v-if="info.platform" class="app-meta">{{ info.platform }}</span>
              <span v-if="info.package" class="app-meta">{{ info.package }}</span>
            </div>
            <div class="app-actions">
              <a v-if="!state.isApp" :href="info.downloadUrl" class="btn btn-primary btn-lg" download="studyhub-app.apk">
                <AppIcon name="download" :size="18" /> 下载 APP（Android）
              </a>
              <router-link to="/" class="btn btn-ghost btn-lg">{{ state.isApp ? '返回首页' : '先访问网页版' }}</router-link>
            </div>
            <p class="form-hint" style="display: flex; align-items: center; gap: 6px">
              <AppIcon v-if="isStandalone || state.isApp" name="checkCircle" :size="15" style="color: #5eead4; flex-shrink: 0" />
              <span>{{ state.isApp ? '你当前已在 APP 内打开本站。' : isStandalone ? '你当前已在使用桌面 / 独立窗口模式打开本站。' : info.qrHint }}</span>
            </p>
          </div>

          <div class="phone-mock" aria-hidden="true">
            <div class="phone-notch"></div>
            <div class="phone-pills"><i></i><i></i><i></i><i></i></div>
            <div class="phone-rows">
              <div v-for="(c, i) in ['#ff5f7e', '#21b6a8', '#f59a2b', '#34b96a', '#3d9bf0', '#8f7bf5']" :key="i" class="phone-row">
                <span class="pr-icon" :style="{ background: c }"></span>
                <span class="pr-words">
                  <i style="width: 42px"></i><i style="width: 34px"></i><i style="width: 46px"></i><i style="width: 30px"></i>
                </span>
              </div>
            </div>
            <div class="phone-tab"><i></i><i></i><i></i><i></i><i></i><i></i></div>
          </div>
        </section>

        <div class="app-info-grid">
          <div class="app-info-card">
            <h3><AppIcon name="star" :size="18" style="color: #f5c451" /> 核心功能</h3>
            <ul>
              <li v-for="f in features" :key="f">
                <AppIcon name="check" :size="15" class="li-dot" />
                <span>{{ f }}</span>
              </li>
            </ul>
          </div>
          <div class="app-info-card">
            <h3><AppIcon name="retry" :size="18" style="color: #c4b5fd" /> 更新日志 {{ info.version }}</h3>
            <ul>
              <li v-for="c in changelog" :key="c">
                <span class="li-dot">•</span>
                <span>{{ c }}</span>
              </li>
            </ul>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>
