<script setup>
import { onMounted, reactive, ref } from 'vue'
import { api } from '../../api'
import { toast, loadSite, loadHome } from '../../store'
import AppIcon from '../../components/AppIcon.vue'

// 站点设置：基本信息 / 注册与评论 / APP 版本 / 番茄钟默认值 / 热搜 / 维护模式，以及备份与统计重置。
const loading = ref(true)
const saving = ref(false)
const error = ref('')
const resetConfirm = ref('')

const form = reactive({
  siteName: '', slogan: '', icp: '', countdown: '', aboutMd: '',
  registrationOpen: true, registerNotice: '', commentReview: false, commentCooldown: 10, sensitiveText: '', vipFreeEnabled: true,
  appLatest: '', appMin: '', appNotes: '', appForce: false, appUrl: '', appUpdated: '',
  pomoFocus: 25, pomoShort: 5, pomoLong: 15, longEvery: 4,
  hotText: '', maintenance: false, maintenanceNotice: '',
})

function fill(s) {
  Object.assign(form, {
    siteName: s.siteName || '', slogan: s.slogan || '', icp: s.icp || '', countdown: s.countdown || '', aboutMd: s.aboutMd || '',
    registrationOpen: !!s.registrationOpen, registerNotice: s.registerNotice || '', commentReview: !!s.commentReview, commentCooldown: Number(s.commentCooldown) || 0,
    sensitiveText: (s.sensitiveWords || []).join('\n'), vipFreeEnabled: s.vipFreeEnabled !== false,
    appLatest: (s.app && s.app.latest) || '', appMin: (s.app && s.app.min) || '', appNotes: ((s.app && s.app.notes) || []).join('\n'),
    appForce: !!(s.app && s.app.force), appUrl: (s.app && s.app.downloadUrl) || '', appUpdated: (s.app && s.app.updated) || '',
    pomoFocus: (s.pomo && s.pomo.focus) || 25, pomoShort: (s.pomo && s.pomo.short) || 5, pomoLong: (s.pomo && s.pomo.long) || 15, longEvery: (s.pomo && s.pomo.longEvery) || 4,
    hotText: (s.hotSearches || []).join('\n'), maintenance: !!s.maintenance, maintenanceNotice: s.maintenanceNotice || '',
  })
}

const lines = (t) => t.split('\n').map((x) => x.trim()).filter(Boolean)

async function load() {
  loading.value = true
  error.value = ''
  try {
    const res = await api('/admin/settings')
    fill(res.settings || {})
  } catch (e) {
    error.value = e.message || '加载失败'
  } finally {
    loading.value = false
  }
}

async function save() {
  if (saving.value) return
  if (!form.siteName.trim()) {
    toast('站点名称不能为空')
    return
  }
  saving.value = true
  try {
    const body = {
      siteName: form.siteName.trim(), slogan: form.slogan.trim(), icp: form.icp.trim(), countdown: form.countdown, aboutMd: form.aboutMd,
      registrationOpen: form.registrationOpen, registerNotice: form.registerNotice.trim(), commentReview: form.commentReview,
      commentCooldown: Math.max(0, Number(form.commentCooldown) || 0), sensitiveWords: lines(form.sensitiveText), vipFreeEnabled: form.vipFreeEnabled,
      app: { latest: form.appLatest.trim(), min: form.appMin.trim(), notes: lines(form.appNotes), force: form.appForce, downloadUrl: form.appUrl.trim(), updated: form.appUpdated },
      pomo: { focus: Number(form.pomoFocus) || 25, short: Number(form.pomoShort) || 5, long: Number(form.pomoLong) || 15, longEvery: Math.max(2, Number(form.longEvery) || 4) },
      hotSearches: lines(form.hotText), maintenance: form.maintenance, maintenanceNotice: form.maintenanceNotice.trim(),
    }
    await api('/admin/settings', { method: 'PUT', body })
    toast('站点设置已保存，已立即生效', 'ok')
    loadSite(true).catch(() => {})
    loadHome(true).catch(() => {})
  } catch (e) {
    toast(e.message || '保存失败', 'error')
  } finally {
    saving.value = false
  }
}

async function resetStats() {
  if (resetConfirm.value !== 'RESET') {
    toast('请输入 RESET 以确认')
    return
  }
  try {
    await api('/admin/reset-stats', { method: 'POST', body: { confirm: 'RESET' } })
    resetConfirm.value = ''
    toast('播放量 / 广告 / 每日统计已清空', 'ok')
  } catch (e) {
    toast(e.message || '操作失败', 'error')
  }
}

onMounted(load)
</script>

<template>
  <div>
    <div v-if="loading" class="adm-empty"><span class="spinner"></span></div>
    <div v-else-if="error" class="adm-empty"><AppIcon name="wifi" :size="26" /><p>{{ error }}</p><button class="btn btn-primary btn-sm" type="button" @click="load">重试</button></div>

    <form v-else class="adm-form" @submit.prevent="save">
      <section class="adm-card">
        <h2>基本信息</h2>
        <div class="adm-two-col">
          <label class="adm-field"><span>站点名称</span><input v-model="form.siteName" class="input" type="text" maxlength="30" /></label>
          <label class="adm-field"><span>标语</span><input v-model="form.slogan" class="input" type="text" maxlength="60" /></label>
        </div>
        <div class="adm-two-col">
          <label class="adm-field"><span>高考倒计时日期</span><input v-model="form.countdown" class="input" type="date" /></label>
          <label class="adm-field"><span>备案号（显示在页脚）</span><input v-model="form.icp" class="input" type="text" maxlength="60" /></label>
        </div>
        <label class="adm-field"><span>关于本站（Markdown，留空则使用默认介绍）</span><textarea v-model="form.aboutMd" class="input mono" rows="6"></textarea></label>
      </section>

      <section class="adm-card">
        <h2>注册与互动</h2>
        <div class="adm-check-row">
          <label class="adm-check"><input v-model="form.registrationOpen" type="checkbox" /> 开放注册（关闭后仅已有账号可登录）</label>
          <label class="adm-check"><input v-model="form.commentReview" type="checkbox" /> 评论先审后发</label>
          <label class="adm-check"><input v-model="form.vipFreeEnabled" type="checkbox" /> 允许用户一键免费领取 VIP</label>
        </div>
        <label class="adm-field"><span>注册提示（显示在注册表单下方，选填）</span><input v-model="form.registerNotice" class="input" type="text" maxlength="200" /></label>
        <label class="adm-field"><span>发言冷却（秒，0 = 不限制）</span><input v-model.number="form.commentCooldown" class="input adm-input-xs" type="number" min="0" max="600" /></label>
        <label class="adm-field"><span>敏感词（每行一个，命中的评论无法发表）</span><textarea v-model="form.sensitiveText" class="input" rows="4"></textarea></label>
      </section>

      <section class="adm-card">
        <h2>APP 版本</h2>
        <p class="muted-text" style="margin-bottom: 12px">APP 内会与「最新版本」比对，低于最低版本时强制更新，否则每日提醒一次。新 APK 上传到服务器后，在这里更新版本号即可。</p>
        <div class="adm-two-col">
          <label class="adm-field"><span>最新版本号</span><input v-model="form.appLatest" class="input" type="text" maxlength="20" placeholder="1.1.0" /></label>
          <label class="adm-field"><span>最低可用版本（低于则强制更新）</span><input v-model="form.appMin" class="input" type="text" maxlength="20" placeholder="1.0.0" /></label>
        </div>
        <div class="adm-two-col">
          <label class="adm-field"><span>下载地址</span><input v-model="form.appUrl" class="input" type="text" placeholder="/downloads/studyhub-app.apk" /></label>
          <label class="adm-field"><span>发布日期</span><input v-model="form.appUpdated" class="input" type="text" maxlength="20" placeholder="2026-12-19" /></label>
        </div>
        <label class="adm-field"><span>更新内容（每行一条，显示在更新弹窗里）</span><textarea v-model="form.appNotes" class="input" rows="4"></textarea></label>
        <label class="adm-check"><input v-model="form.appForce" type="checkbox" /> 所低于最新版本的 APP 都必须更新后才能继续使用</label>
      </section>

      <div class="adm-two">
        <section class="adm-card">
          <h2>番茄钟默认值</h2>
          <p class="muted-text" style="margin-bottom: 12px">未调整过设置的用户（含游客）使用的时长。</p>
          <div class="adm-two-col">
            <label class="adm-field"><span>专注（分钟）</span><input v-model.number="form.pomoFocus" class="input" type="number" min="1" max="120" /></label>
            <label class="adm-field"><span>短休息（分钟）</span><input v-model.number="form.pomoShort" class="input" type="number" min="1" max="30" /></label>
          </div>
          <div class="adm-two-col">
            <label class="adm-field"><span>长休息（分钟）</span><input v-model.number="form.pomoLong" class="input" type="number" min="1" max="60" /></label>
            <label class="adm-field"><span>几个番茄钟后长休息</span><input v-model.number="form.longEvery" class="input" type="number" min="2" max="8" /></label>
          </div>
        </section>
        <section class="adm-card">
          <h2>热搜词</h2>
          <p class="muted-text" style="margin-bottom: 12px">显示在搜索页，每行一个。</p>
          <textarea v-model="form.hotText" class="input" rows="8"></textarea>
        </section>
      </div>

      <section class="adm-card">
        <h2>维护模式</h2>
        <label class="adm-check"><input v-model="form.maintenance" type="checkbox" /> 开启维护模式（除管理员外的所有用户都会看到维护页）</label>
        <label class="adm-field"><span>维护提示</span><input v-model="form.maintenanceNotice" class="input" type="text" maxlength="200" placeholder="站点维护中，预计 22:30 恢复" /></label>
      </section>

      <div class="settings-actions" style="margin-top: 4px">
        <button type="submit" class="btn btn-primary" :disabled="saving"><span v-if="saving" class="spinner" style="width: 15px; height: 15px; border-width: 2px"></span>{{ saving ? '保存中…' : '保存全部设置' }}</button>
      </div>
    </form>

    <section v-if="!loading && !error" class="adm-card">
      <h2>数据</h2>
      <div class="adm-two-col">
        <div class="adm-data-box">
          <b>数据备份</b>
          <p class="muted-text">下载完整的站点数据（用户、内容修改、评论、记录、设置），可在服务器上直接替换 data 目录里的 store.json。</p>
          <a class="btn btn-ghost btn-sm" href="/api/admin/backup" download><AppIcon name="database" :size="14" /> 下载数据备份</a>
        </div>
        <div class="adm-data-box">
          <b>重置统计数据</b>
          <p class="muted-text">清空知识点播放量、广告曝光 / 点击与每日统计，不影响用户数据。此操作不可撤销。</p>
          <div class="adm-action-row">
            <input v-model="resetConfirm" class="input input-sm adm-input-m" type="text" placeholder="输入 RESET 确认" />
            <button type="button" class="btn btn-danger btn-sm" :disabled="resetConfirm !== 'RESET'" @click="resetStats">清空统计</button>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>
