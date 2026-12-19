<script setup>
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api'
import { state, toast, setUser } from '../store'
import AppIcon from '../components/AppIcon.vue'
import { fmtDate } from '../utils'

const router = useRouter()
const claiming = ref(false)

const benefits = [
  { icon: 'play', title: '全站视频高清无阻', desc: '101 个知识点精讲视频随时看，倍速、画中画、断点续播全支持。' },
  { icon: 'folder', title: 'VIP 资料库免费下载', desc: '高频词汇、核心概念、作文素材等 VIP 专享资料在线阅读 + 下载。' },
  { icon: 'shield', title: '会员专属标识', desc: '个人中心与评论区展示 VIP 标识，资料库全部解锁。' },
  { icon: 'timer', title: '学习效率工具', desc: '公式速查、番茄钟、高考倒计时，配合视频学习效率翻倍。' },
]

const isVip = computed(() => !!(state.user && state.user.vipActive))

// 全部免费：登录后点一次即可领取永久 VIP（后台「站点设置」可关闭领取）
async function claim() {
  if (!state.user) {
    toast('请先登录后免费领取 VIP')
    router.push({ path: '/login', query: { redirect: '/vip' } })
    return
  }
  if (claiming.value) return
  claiming.value = true
  try {
    const res = await api('/me/vip/free', { method: 'POST' })
    setUser(res.user)
    toast('永久 VIP 已开通', 'ok', 3000)
  } catch (e) {
    toast(e.message || '领取失败，请稍后重试', 'error')
  } finally {
    claiming.value = false
  }
}
</script>

<template>
  <div class="page">
    <div class="container">
      <!-- 仅供娱乐 · 全部免费：点击即可获取 VIP -->
      <section class="vip-free-banner">
        <div class="vip-free-main">
          <span class="vip-free-tag"><AppIcon name="vip" :size="13" /> 仅供娱乐 · 全部免费</span>
          <h2>本站全部免费，点击即可获取 VIP</h2>
          <p>
            本页面为个人学习与娱乐演示站点，不涉及任何真实付费。
            {{ state.user ? (isVip ? '你已经是 VIP 会员，可随时点击按钮续期。' : '点击右侧按钮，立即免费领取永久 VIP。') : '请先登录账号，再点击按钮免费领取永久 VIP。' }}
          </p>
        </div>
        <button class="btn btn-primary btn-lg vip-free-btn" type="button" :disabled="claiming" @click="claim">
          <AppIcon name="vip" :size="18" /> {{ isVip ? '已获取 VIP · 点击续期' : '点击免费获取 VIP' }}
        </button>
      </section>

      <section class="vip-hero">
        <div class="vip-hero-row">
          <div style="display: flex; align-items: center; gap: 16px; min-width: 0">
            <span class="vip-crown"><AppIcon name="vip" :size="32" :stroke-width="2" /></span>
            <div>
              <h1>VIP 会员</h1>
              <p>解锁全部视频、VIP 资料库与专属学习权益</p>
            </div>
          </div>
          <div class="vip-status">
            <template v-if="state.user">
              <template v-if="isVip">
                <b><AppIcon name="vip" :size="15" /> VIP 已开通</b>
                有效期至 {{ fmtDate(state.user.vipExpire) }}（{{ state.user.nickname }}）
              </template>
              <template v-else>
                <b>当前为普通用户</b>
                点击上方按钮即可免费获取 VIP
              </template>
            </template>
            <template v-else>
              <b>尚未登录</b>
              登录后即可免费领取 VIP
            </template>
          </div>
        </div>
      </section>

      <div class="vip-benefits">
        <div v-for="b in benefits" :key="b.title" class="vip-benefit">
          <span class="vb-icon"><AppIcon :name="b.icon" :size="19" /></span>
          <b>{{ b.title }}</b>
          <span>{{ b.desc }}</span>
        </div>
      </div>
    </div>
  </div>
</template>
