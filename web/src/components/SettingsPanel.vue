<script setup>
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { state, setUser, toast, logout, loadHome } from '../store'
import { settings, updateSettings } from '../settings'
import { clearLocalStudyData, localFav, localNote, localMastery, localWrong } from '../localdata'
import { fmtDate } from '../utils'
import AppIcon from './AppIcon.vue'

// 设置中心：登录后全部设置（含账号资料）保存到云端；未登录只能调整通用项，保存在本机。
const props = defineProps({
  open: { type: Boolean, default: false },
  initial: { type: String, default: '' },
})
const emit = defineEmits(['close', 'saved'])

const route = useRoute()
const router = useRouter()

const tab = ref('player')
const saving = ref(false)
const formError = ref('')
const pwSaving = ref(false)
const pwError = ref('')
const working = ref(false)

const avatarIcons = ['user', 'star', 'book', 'bulb', 'fire', 'target', 'atom', 'dna', 'shield', 'vip', 'timer', 'sigma', 'globe', 'scale']
const avatarColors = ['#5b8cff', '#21b6a8', '#f59a2b', '#34b96a', '#3d9bf0', '#8f7bf5', '#ff5f7e', '#e05a6a', '#c9922e', '#1fa9a0', '#5b7bf0', '#64748b']
const grades = ['初三', '高一', '高二', '高三', '大学', '其他']

const form = reactive({ nickname: '', bio: '', avatarColor: '#5b8cff', avatarIcon: 'user', grade: '', learning: [], goals: [] })
const pw = reactive({ old: '', next: '', confirm: '' })
const fb = reactive({ content: '', contact: '' })
const deletePw = ref('')
const confirmDelete = ref(false)

const speedOptions = [0.5, 0.75, 1, 1.25, 1.5, 2]
const longPressOptions = [1.5, 2, 3]
const skipOptions = [5, 10, 15, 30]
const fontOptions = [
  { value: 'small', label: '小' },
  { value: 'normal', label: '标准' },
  { value: 'large', label: '大' },
]

const subjects = computed(() => (state.home && state.home.subjects) || [])

const nav = computed(() => {
  const items = []
  if (state.user) {
    items.push({ key: 'account', label: '账号资料', icon: 'user' })
    items.push({ key: 'password', label: '修改密码', icon: 'lock' })
  }
  items.push(
    { key: 'player', label: '播放', icon: 'play' },
    { key: 'display', label: '显示', icon: 'eye' },
    { key: 'notify', label: '通知', icon: 'bell' },
    { key: 'pomo', label: '番茄钟', icon: 'timer' },
    { key: 'data', label: '数据', icon: 'database' },
    { key: 'feedback', label: '意见反馈', icon: 'send' }
  )
  return items
})

function fillFromUser() {
  formError.value = ''
  pwError.value = ''
  pw.old = pw.next = pw.confirm = ''
  deletePw.value = ''
  confirmDelete.value = false
  const u = state.user
  if (!u) return
  form.nickname = u.nickname || ''
  form.bio = u.bio || ''
  form.avatarColor = u.avatarColor || '#5b8cff'
  form.avatarIcon = u.avatarIcon || 'user'
  form.grade = u.grade || ''
  form.learning = [...(u.learning || [])]
  form.goals = [...(u.goals || [])]
}

function close() {
  emit('close')
}

function onKeydown(e) {
  if (e.key === 'Escape' && props.open) close()
}

watch(
  () => props.open,
  (v) => {
    if (v) {
      tab.value = props.initial || (state.user ? 'account' : 'player')
      fillFromUser()
      document.body.style.overflow = 'hidden'
      if (!subjects.value.length) loadHome().catch(() => {})
    } else {
      document.body.style.overflow = ''
    }
  }
)

onMounted(() => window.addEventListener('keydown', onKeydown))
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown)
  document.body.style.overflow = ''
})

// ---- 通用设置 ----
function bump(key, delta, min, max) {
  const next = Math.min(max, Math.max(min, Number(settings[key]) + delta))
  updateSettings({ [key]: next })
}

async function toggleNotify(key) {
  const on = !settings[key]
  if (on && key === 'desktopNotify' && 'Notification' in window && Notification.permission === 'default') {
    try {
      const perm = await Notification.requestPermission()
      if (perm !== 'granted') {
        toast('浏览器未授予通知权限，请在地址栏的站点设置里开启')
        return
      }
    } catch {
      /* ignore */
    }
  }
  updateSettings({ [key]: on })
}

function toggleSubject(list, id) {
  const i = list.indexOf(id)
  if (i >= 0) list.splice(i, 1)
  else if (list.length < 6) list.push(id)
}

// ---- 账号资料 ----
async function saveProfile() {
  if (saving.value) return
  formError.value = ''
  const nickname = form.nickname.trim()
  const bio = form.bio.trim()
  if (!nickname) {
    formError.value = '昵称不能为空'
    return
  }
  if ([...nickname].length > 20) {
    formError.value = '昵称不能超过 20 个字符'
    return
  }
  if ([...bio].length > 80) {
    formError.value = '个性签名不能超过 80 个字符'
    return
  }
  saving.value = true
  try {
    const res = await api('/me/profile', {
      method: 'PUT',
      body: {
        nickname,
        bio,
        avatarColor: form.avatarColor,
        avatarIcon: form.avatarIcon,
        grade: form.grade,
        learning: form.learning,
        goals: form.goals,
      },
    })
    setUser(res.user)
    toast('资料已保存，推荐内容会随之更新', 'ok')
    emit('saved', res.user)
  } catch (e) {
    formError.value = e.message || '保存失败，请稍后重试'
  } finally {
    saving.value = false
  }
}

async function savePassword() {
  if (pwSaving.value) return
  pwError.value = ''
  if (!pw.old) {
    pwError.value = '请输入原密码'
    return
  }
  if (pw.next.length < 6) {
    pwError.value = '新密码至少 6 位'
    return
  }
  if (pw.next !== pw.confirm) {
    pwError.value = '两次输入的新密码不一致'
    return
  }
  if (pw.next === pw.old) {
    pwError.value = '新密码不能与原密码相同'
    return
  }
  pwSaving.value = true
  try {
    await api('/me/password', { method: 'POST', body: { oldPassword: pw.old, newPassword: pw.next } })
    toast('密码已修改，下次请使用新密码登录', 'ok', 3000)
    pw.old = pw.next = pw.confirm = ''
    tab.value = 'account'
  } catch (e) {
    pwError.value = e.message || '修改失败，请稍后重试'
  } finally {
    pwSaving.value = false
  }
}

// ---- 数据 ----
async function clearHistory() {
  if (working.value) return
  working.value = true
  try {
    await api('/me/history', { method: 'DELETE' })
    toast('观看历史已清空', 'ok')
  } catch (e) {
    toast(e.message || '操作失败', 'error')
  } finally {
    working.value = false
  }
}

function exportLocal() {
  const data = {
    favorites: localFav.list(),
    wrongbook: localWrong.counts(),
    notes: localNote.all(),
    mastery: localMastery.all(),
    settings: { ...settings },
    exportedAt: new Date().toISOString(),
  }
  const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = 'studyhub-local-data.json'
  document.body.appendChild(a)
  a.click()
  a.remove()
  setTimeout(() => URL.revokeObjectURL(url), 2000)
}

function clearLocal() {
  clearLocalStudyData()
  localFav.clear()
  localWrong.clear()
  localNote.clear()
  localMastery.clear()
  toast('本机学习数据已清空', 'ok')
  close()
}

async function doLogout() {
  await logout()
  toast('已退出登录')
  close()
  router.push('/')
}

async function deleteAccount() {
  if (working.value) return
  if (!deletePw.value) {
    toast('请输入登录密码以确认注销')
    return
  }
  working.value = true
  try {
    await api('/me/account', { method: 'DELETE', body: { password: deletePw.value } })
    setUser(null)
    toast('账号已注销，感谢你的使用')
    close()
    router.push('/')
  } catch (e) {
    toast(e.message || '注销失败', 'error')
  } finally {
    working.value = false
  }
}

// ---- 反馈 ----
async function sendFeedback() {
  if (working.value) return
  const content = fb.content.trim()
  if (content.length < 5) {
    toast('反馈内容至少 5 个字')
    return
  }
  working.value = true
  try {
    await api('/feedback', { method: 'POST', body: { content, contact: fb.contact.trim(), page: route.fullPath } })
    fb.content = ''
    fb.contact = ''
    toast('反馈已提交，感谢你的建议', 'ok')
  } catch (e) {
    toast(e.message || '提交失败', 'error')
  } finally {
    working.value = false
  }
}
</script>

<template>
  <teleport to="body">
    <transition name="fade">
      <div v-if="open" class="modal-mask" @click.self="close">
        <div class="settings-modal" role="dialog" aria-modal="true" aria-label="设置">
          <div class="settings-head">
            <div>
              <h2>设置</h2>
              <div class="settings-sync">
                <AppIcon :name="state.user ? 'cloud' : 'download'" :size="13" />
                {{ state.user ? '已登录 · 修改后自动同步到云端' : '未登录 · 设置只保存在本机浏览器' }}
              </div>
            </div>
            <button class="icon-btn" type="button" aria-label="关闭" @click="close">
              <AppIcon name="close" :size="18" />
            </button>
          </div>

          <div class="settings-body">
            <nav class="settings-nav" aria-label="设置分类">
              <button
                v-for="item in nav"
                :key="item.key"
                type="button"
                :class="{ active: tab === item.key }"
                @click="tab = item.key"
              >
                <AppIcon :name="item.icon" :size="16" /> {{ item.label }}
              </button>
            </nav>

            <div class="settings-content">
              <!-- 账号资料 -->
              <form v-if="tab === 'account' && state.user" class="settings-form" @submit.prevent="saveProfile">
                <div class="settings-preview">
                  <span class="settings-avatar" :style="{ background: form.avatarColor }">
                    <AppIcon :name="form.avatarIcon" :size="32" :stroke-width="1.9" />
                  </span>
                  <div style="min-width: 0">
                    <div class="settings-preview-name">{{ form.nickname.trim() || state.user.nickname }}</div>
                    <div class="settings-preview-sub">@{{ state.user.username }}<template v-if="form.grade"> · {{ form.grade }}</template> · {{ fmtDate(state.user.createdAt) }} 加入</div>
                  </div>
                </div>

                <div class="field">
                  <label>头像</label>
                  <div class="avatar-row">
                    <div class="icon-picker" role="group" aria-label="选择头像图标">
                      <button
                        v-for="ic in avatarIcons"
                        :key="ic"
                        type="button"
                        class="icon-option"
                        :class="{ active: form.avatarIcon === ic }"
                        :aria-label="`头像图标 ${ic}`"
                        :aria-pressed="form.avatarIcon === ic"
                        @click="form.avatarIcon = ic"
                      >
                        <AppIcon :name="ic" :size="18" />
                      </button>
                    </div>
                    <div class="color-picker" role="group" aria-label="选择头像颜色">
                      <button
                        v-for="c in avatarColors"
                        :key="c"
                        type="button"
                        class="color-option"
                        :class="{ active: form.avatarColor === c }"
                        :style="{ background: c }"
                        :aria-label="`头像颜色 ${c}`"
                        :aria-pressed="form.avatarColor === c"
                        @click="form.avatarColor = c"
                      >
                        <AppIcon v-if="form.avatarColor === c" name="check" :size="15" :stroke-width="2.6" />
                      </button>
                    </div>
                  </div>
                </div>

                <div class="field">
                  <label for="sp-nick">昵称</label>
                  <input id="sp-nick" v-model="form.nickname" class="input" type="text" maxlength="20" placeholder="1~20 个字符" autocomplete="nickname" />
                </div>
                <div class="field">
                  <label for="sp-bio">个性签名</label>
                  <textarea id="sp-bio" v-model="form.bio" class="input" rows="2" maxlength="80" placeholder="一句话介绍自己（最多 80 字）"></textarea>
                  <div class="settings-counter">{{ form.bio.length }} / 80</div>
                </div>
                <div class="field">
                  <label for="sp-grade">当前年级</label>
                  <select id="sp-grade" v-model="form.grade" class="input settings-select">
                    <option value="">不设置</option>
                    <option v-for="g in grades" :key="g" :value="g">{{ g }}</option>
                  </select>
                </div>
                <div class="field">
                  <label>正在学的科目</label>
                  <div v-if="subjects.length" class="chip-row">
                    <button
                      v-for="s in subjects"
                      :key="'l' + s.id"
                      type="button"
                      class="chip"
                      :class="{ active: form.learning.includes(s.id) }"
                      @click="toggleSubject(form.learning, s.id)"
                    >
                      {{ s.name }}
                    </button>
                  </div>
                  <p v-else class="settings-help">正在加载学科列表…</p>
                </div>
                <div class="field">
                  <label>想要学的科目</label>
                  <div v-if="subjects.length" class="chip-row">
                    <button
                      v-for="s in subjects"
                      :key="'g' + s.id"
                      type="button"
                      class="chip"
                      :class="{ active: form.goals.includes(s.id) }"
                      @click="toggleSubject(form.goals, s.id)"
                    >
                      {{ s.name }}
                    </button>
                  </div>
                  <p v-else class="settings-help">正在加载学科列表…</p>
                  <p class="settings-help">这些信息用于首页的「为你推荐」，最多各选 6 科。</p>
                </div>

                <div v-if="formError" class="form-error">{{ formError }}</div>
                <div class="settings-actions">
                  <button type="button" class="btn btn-ghost" @click="close">取消</button>
                  <button type="submit" class="btn btn-primary" :disabled="saving">
                    <span v-if="saving" class="spinner" style="width: 15px; height: 15px; border-width: 2px"></span>
                    {{ saving ? '保存中…' : '保存资料' }}
                  </button>
                </div>
              </form>

              <!-- 修改密码 -->
              <form v-else-if="tab === 'password' && state.user" class="settings-form" @submit.prevent="savePassword">
                <div class="settings-pw-tip">
                  <AppIcon name="shield" :size="16" style="flex-shrink: 0; color: #a9c1ff" />
                  <span>修改密码后当前登录状态保持不变，下次登录请使用新密码。</span>
                </div>
                <div class="field">
                  <label for="sp-old">原密码</label>
                  <input id="sp-old" v-model="pw.old" class="input" type="password" autocomplete="current-password" placeholder="请输入当前密码" />
                </div>
                <div class="field">
                  <label for="sp-new">新密码</label>
                  <input id="sp-new" v-model="pw.next" class="input" type="password" autocomplete="new-password" placeholder="至少 6 位" maxlength="64" />
                </div>
                <div class="field">
                  <label for="sp-confirm">确认新密码</label>
                  <input id="sp-confirm" v-model="pw.confirm" class="input" type="password" autocomplete="new-password" placeholder="再输入一次新密码" maxlength="64" />
                </div>
                <div v-if="pwError" class="form-error">{{ pwError }}</div>
                <div class="settings-actions">
                  <button type="button" class="btn btn-ghost" @click="tab = 'account'">返回</button>
                  <button type="submit" class="btn btn-primary" :disabled="pwSaving">
                    <span v-if="pwSaving" class="spinner" style="width: 15px; height: 15px; border-width: 2px"></span>
                    {{ pwSaving ? '提交中…' : '确认修改' }}
                  </button>
                </div>
              </form>

              <!-- 播放 -->
              <div v-else-if="tab === 'player'" class="settings-form">
                <div class="set-row">
                  <div class="set-info"><b>默认倍速</b><span>打开视频时默认使用的播放速度</span></div>
                  <div class="segmented">
                    <button v-for="v in speedOptions" :key="v" type="button" :class="{ active: settings.speed === v }" @click="updateSettings({ speed: v })">{{ v }}x</button>
                  </div>
                </div>
                <div class="set-row">
                  <div class="set-info"><b>自动连播</b><span>播完后 5 秒自动播放同学科的下一个知识点</span></div>
                  <button type="button" class="switch" :class="{ on: settings.autoNext }" role="switch" :aria-checked="settings.autoNext" @click="updateSettings({ autoNext: !settings.autoNext })"><i></i></button>
                </div>
                <div class="set-row">
                  <div class="set-info"><b>长按倍速</b><span>在视频上按住不放时临时使用的速度，松手恢复</span></div>
                  <div class="segmented">
                    <button v-for="v in longPressOptions" :key="v" type="button" :class="{ active: settings.longPressSpeed === v }" @click="updateSettings({ longPressSpeed: v })">{{ v }}x</button>
                  </div>
                </div>
                <div class="set-row">
                  <div class="set-info"><b>快进 / 后退</b><span>双击左右区域、方向键每次跳转的秒数</span></div>
                  <div class="segmented">
                    <button v-for="v in skipOptions" :key="v" type="button" :class="{ active: settings.skip === v }" @click="updateSettings({ skip: v })">{{ v }}s</button>
                  </div>
                </div>
                <div class="set-row">
                  <div class="set-info"><b>手势调节进度</b><span>触屏上左右滑动拖动进度，右侧上下滑动调音量，左侧调亮度</span></div>
                  <button type="button" class="switch" :class="{ on: settings.gestureSeek }" role="switch" :aria-checked="settings.gestureSeek" @click="updateSettings({ gestureSeek: !settings.gestureSeek })"><i></i></button>
                </div>
                <p class="settings-help">播放器快捷键：空格 播放/暂停 · ←/→ 快退/快进 · ↑/↓ 音量 · M 静音 · F 全屏 · 数字键 跳到对应百分比</p>
              </div>

              <!-- 显示 -->
              <div v-else-if="tab === 'display'" class="settings-form">
                <div class="set-row">
                  <div class="set-info"><b>字体大小</b><span>正文字号，影响全站</span></div>
                  <div class="segmented">
                    <button v-for="o in fontOptions" :key="o.value" type="button" :class="{ active: settings.fontScale === o.value }" @click="updateSettings({ fontScale: o.value })">{{ o.label }}</button>
                  </div>
                </div>
                <div class="set-row">
                  <div class="set-info"><b>减少动效</b><span>关闭过渡动画，低配置设备更流畅</span></div>
                  <button type="button" class="switch" :class="{ on: settings.reduceMotion }" role="switch" :aria-checked="settings.reduceMotion" @click="updateSettings({ reduceMotion: !settings.reduceMotion })"><i></i></button>
                </div>
                <div class="set-row">
                  <div class="set-info"><b>紧凑模式</b><span>缩小卡片间距，一屏显示更多内容</span></div>
                  <button type="button" class="switch" :class="{ on: settings.compact }" role="switch" :aria-checked="settings.compact" @click="updateSettings({ compact: !settings.compact })"><i></i></button>
                </div>
                <div class="set-row">
                  <div class="set-info"><b>首页悬浮专题</b><span>首页两侧悬浮的专题推荐卡片</span></div>
                  <button type="button" class="switch" :class="{ on: settings.homeAds }" role="switch" :aria-checked="settings.homeAds" @click="updateSettings({ homeAds: !settings.homeAds })"><i></i></button>
                </div>
              </div>

              <!-- 通知 -->
              <div v-else-if="tab === 'notify'" class="settings-form">
                <div class="set-row">
                  <div class="set-info"><b>番茄钟提示音</b><span>专注与休息结束时播放提示音</span></div>
                  <button type="button" class="switch" :class="{ on: settings.pomoSound }" role="switch" :aria-checked="settings.pomoSound" @click="toggleNotify('pomoSound')"><i></i></button>
                </div>
                <div v-if="!state.isApp" class="set-row">
                  <div class="set-info"><b>桌面通知</b><span>番茄钟结束时弹出系统通知（需要浏览器授权）</span></div>
                  <button type="button" class="switch" :class="{ on: settings.desktopNotify }" role="switch" :aria-checked="settings.desktopNotify" @click="toggleNotify('desktopNotify')"><i></i></button>
                </div>
                <div class="set-row">
                  <div class="set-info"><b>新版本提醒</b><span>有新版本时在首页提示更新</span></div>
                  <button type="button" class="switch" :class="{ on: settings.updateRemind }" role="switch" :aria-checked="settings.updateRemind" @click="updateSettings({ updateRemind: !settings.updateRemind })"><i></i></button>
                </div>
                <p v-if="state.isApp" class="settings-help">APP 内的番茄钟提醒由系统闹钟接管：熄屏后也会响铃并弹出全屏提醒，不受网页通知权限限制。</p>
              </div>

              <!-- 番茄钟 -->
              <div v-else-if="tab === 'pomo'" class="settings-form">
                <div class="set-row">
                  <div class="set-info"><b>专注时长</b><span>一个番茄钟的时长</span></div>
                  <div class="stepper">
                    <button type="button" aria-label="减少" @click="bump('pomoFocus', -5, 5, 120)">−</button>
                    <b>{{ settings.pomoFocus }}</b><span class="stepper-unit">分钟</span>
                    <button type="button" aria-label="增加" @click="bump('pomoFocus', 5, 5, 120)">+</button>
                  </div>
                </div>
                <div class="set-row">
                  <div class="set-info"><b>短休息</b><span>每个番茄钟之间的休息</span></div>
                  <div class="stepper">
                    <button type="button" aria-label="减少" @click="bump('pomoShort', -1, 1, 30)">−</button>
                    <b>{{ settings.pomoShort }}</b><span class="stepper-unit">分钟</span>
                    <button type="button" aria-label="增加" @click="bump('pomoShort', 1, 1, 30)">+</button>
                  </div>
                </div>
                <div class="set-row">
                  <div class="set-info"><b>长休息</b><span>完成若干个番茄钟后的较长休息</span></div>
                  <div class="stepper">
                    <button type="button" aria-label="减少" @click="bump('pomoLong', -5, 5, 60)">−</button>
                    <b>{{ settings.pomoLong }}</b><span class="stepper-unit">分钟</span>
                    <button type="button" aria-label="增加" @click="bump('pomoLong', 5, 5, 60)">+</button>
                  </div>
                </div>
                <div class="set-row">
                  <div class="set-info"><b>长休息间隔</b><span>每几个番茄钟进入一次长休息</span></div>
                  <div class="stepper">
                    <button type="button" aria-label="减少" @click="bump('longEvery', -1, 2, 8)">−</button>
                    <b>{{ settings.longEvery }}</b><span class="stepper-unit">个</span>
                    <button type="button" aria-label="增加" @click="bump('longEvery', 1, 2, 8)">+</button>
                  </div>
                </div>
                <div class="set-row">
                  <div class="set-info"><b>专注结束自动进入休息</b><span>不用手动点击开始休息</span></div>
                  <button type="button" class="switch" :class="{ on: settings.autoBreak }" role="switch" :aria-checked="settings.autoBreak" @click="updateSettings({ autoBreak: !settings.autoBreak })"><i></i></button>
                </div>
                <div class="set-row">
                  <div class="set-info"><b>休息结束自动开始专注</b><span>适合连续刷题的场景</span></div>
                  <button type="button" class="switch" :class="{ on: settings.autoFocus }" role="switch" :aria-checked="settings.autoFocus" @click="updateSettings({ autoFocus: !settings.autoFocus })"><i></i></button>
                </div>
              </div>

              <!-- 数据 -->
              <div v-else-if="tab === 'data'" class="settings-form">
                <template v-if="state.user">
                  <div class="set-row">
                    <div class="set-info"><b>导出我的数据</b><span>收藏、观看记录、答题记录、笔记、错题本等，JSON 格式</span></div>
                    <a class="btn btn-ghost btn-sm" href="/api/me/export">导出</a>
                  </div>
                  <div class="set-row">
                    <div class="set-info"><b>清空观看历史</b><span>删除全部观看进度记录，收藏不受影响</span></div>
                    <button type="button" class="btn btn-ghost btn-sm" :disabled="working" @click="clearHistory">清空</button>
                  </div>
                  <div class="set-row">
                    <div class="set-info"><b>退出登录</b><span>在本设备上退出当前账号</span></div>
                    <button type="button" class="btn btn-ghost btn-sm" @click="doLogout">退出</button>
                  </div>
                  <div class="danger-zone">
                    <b>注销账号</b>
                    <p>删除账号的全部数据（评论会匿名保留），此操作不可恢复。</p>
                    <div v-if="!confirmDelete" class="settings-actions" style="justify-content: flex-start; margin-top: 10px">
                      <button type="button" class="btn btn-danger btn-sm" @click="confirmDelete = true">申请注销</button>
                    </div>
                    <div v-else class="settings-form" style="margin-top: 10px">
                      <div class="field">
                        <label for="sp-del">输入登录密码确认</label>
                        <input id="sp-del" v-model="deletePw" class="input" type="password" autocomplete="current-password" placeholder="登录密码" />
                      </div>
                      <div class="settings-actions" style="justify-content: flex-start">
                        <button type="button" class="btn btn-ghost btn-sm" @click="confirmDelete = false; deletePw = ''">取消</button>
                        <button type="button" class="btn btn-danger btn-sm" :disabled="working || !deletePw" @click="deleteAccount">{{ working ? '处理中…' : '确认注销' }}</button>
                      </div>
                    </div>
                  </div>
                </template>
                <template v-else>
                  <div class="settings-pw-tip">
                    <AppIcon name="info" :size="16" style="flex-shrink: 0; color: #a9c1ff" />
                    <span>未登录时，收藏、笔记、错题、掌握情况都保存在这台设备的浏览器里。登录后会自动合并到账号。</span>
                  </div>
                  <div class="set-row">
                    <div class="set-info"><b>导出本机数据</b><span>把本机的收藏、笔记、错题导出为 JSON</span></div>
                    <button type="button" class="btn btn-ghost btn-sm" @click="exportLocal">导出</button>
                  </div>
                  <div class="set-row">
                    <div class="set-info"><b>清空本机学习数据</b><span>收藏、笔记、错题、掌握情况与观看进度</span></div>
                    <button type="button" class="btn btn-danger btn-sm" @click="clearLocal">清空</button>
                  </div>
                  <router-link :to="{ path: '/login', query: { redirect: route.fullPath } }" class="btn btn-primary btn-block" style="margin-top: 6px">登录后可同步到云端</router-link>
                </template>
              </div>

              <!-- 意见反馈 -->
              <form v-else class="settings-form" @submit.prevent="sendFeedback">
                <p class="settings-help" style="margin-top: 0">遇到问题或有好点子都可以告诉我们，管理员会通过站内信回复你。</p>
                <div class="field">
                  <label for="fb-content">反馈内容</label>
                  <textarea id="fb-content" v-model="fb.content" class="input" rows="5" maxlength="2000" placeholder="例如：某某知识点的视频打不开 / 希望增加某个功能…（5~2000 字）"></textarea>
                  <div class="settings-counter">{{ fb.content.length }} / 2000</div>
                </div>
                <div class="field">
                  <label for="fb-contact">联系方式（选填）</label>
                  <input id="fb-contact" v-model="fb.contact" class="input" type="text" maxlength="60" placeholder="邮箱 / QQ，方便我们联系你" />
                </div>
                <div class="settings-actions" style="justify-content: flex-end">
                  <button type="submit" class="btn btn-primary" :disabled="working || fb.content.trim().length < 5">
                    <span v-if="working" class="spinner" style="width: 15px; height: 15px; border-width: 2px"></span>
                    {{ working ? '提交中…' : '提交反馈' }}
                  </button>
                </div>
              </form>
            </div>
          </div>
        </div>
      </div>
    </transition>
  </teleport>
</template>
