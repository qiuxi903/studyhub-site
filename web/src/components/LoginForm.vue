<script setup>
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { login, register, toast, state } from '../store'
import AppIcon from './AppIcon.vue'

const props = defineProps({
  redirect: { type: String, default: '' },
  compact: { type: Boolean, default: false },
})
const emit = defineEmits(['success'])

const route = useRoute()
const router = useRouter()
const mode = ref('login')
const form = reactive({ username: '', password: '', nickname: '' })
const loading = ref(false)
const error = ref('')

function switchMode(m) {
  mode.value = m
  error.value = ''
}

async function submit() {
  if (loading.value) return
  error.value = ''
  const username = form.username.trim()
  const password = form.password
  if (!username || !password) {
    error.value = '请输入用户名和密码'
    return
  }
  if (mode.value === 'register' && password.length < 6) {
    error.value = '密码至少 6 位'
    return
  }
  loading.value = true
  try {
    const wasRegister = mode.value === 'register'
    const res = wasRegister ? await register({ username, password, nickname: form.nickname.trim() }) : await login(username, password)
    const user = (res && res.user) || state.user
    if (res && res.becameAdmin) toast('你是本站第一位注册用户，已成为管理员', 'ok', 4000)
    toast(`欢迎，${user.nickname}`, 'ok')
    emit('success', user)
    const target = props.redirect || (route.query.redirect ? String(route.query.redirect) : '')
    const safe = target && target.startsWith('/') && !target.startsWith('/login')
    if (wasRegister) {
      router.replace(safe ? target : '/')
    } else if (safe) {
      router.replace(target)
    } else if (!props.compact) {
      router.replace('/me')
    }
  } catch (e) {
    error.value = e.message || '操作失败，请稍后重试'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div>
    <div class="auth-tabs" role="tablist">
        <button type="button" :class="{ active: mode === 'login' }" @click="switchMode('login')">登录</button>
        <button type="button" :class="{ active: mode === 'register' }" @click="switchMode('register')">注册</button>
      </div>

      <form @submit.prevent="submit">
        <div class="field">
          <label for="lf-username">用户名</label>
          <input
            id="lf-username"
            v-model="form.username"
            class="input"
            type="text"
            autocomplete="username"
            placeholder="3~20 个字符，字母 / 数字 / 中文均可"
            maxlength="20"
          />
        </div>
        <div v-if="mode === 'register'" class="field">
          <label for="lf-nick">昵称（选填）</label>
          <input id="lf-nick" v-model="form.nickname" class="input" type="text" placeholder="展示在评论与个人中心" maxlength="20" />
        </div>
        <div class="field">
          <label for="lf-password">密码</label>
          <input
            id="lf-password"
            v-model="form.password"
            class="input"
            type="password"
            :autocomplete="mode === 'login' ? 'current-password' : 'new-password'"
            placeholder="至少 6 位"
            maxlength="64"
          />
        </div>

        <div v-if="state.siteInfo && state.siteInfo.registerNotice && mode === 'register'" class="auth-notice">
          <AppIcon name="info" :size="15" />
          <span>{{ state.siteInfo.registerNotice }}</span>
        </div>

        <div v-if="error" class="form-error">{{ error }}</div>

        <button class="btn btn-primary btn-block btn-lg" type="submit" :disabled="loading">
          <span v-if="loading" class="spinner" style="width: 16px; height: 16px; border-width: 2px"></span>
          {{ loading ? '请稍候…' : mode === 'login' ? '登录' : '注册并登录' }}
        </button>
      </form>

      <p class="auth-note">
        <AppIcon name="info" :size="14" />
        {{ state.isApp ? '在 APP 内登录后会保持登录状态，直到你主动退出。' : '登录状态保留 30 天，期间打开网站会自动续期。' }}
      </p>
  </div>
</template>
