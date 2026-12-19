<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { toast } from '../store'
import AppIcon from '../components/AppIcon.vue'
import SubjectIcon from '../components/SubjectIcon.vue'
import { renderMarkdown } from '../utils'
import { downloadDoc } from '../download'

const route = useRoute()
const router = useRouter()

const data = ref(null)
const loading = ref(true)
const error = ref('')
const downloading = ref(false)

const doc = computed(() => data.value?.doc)
const locked = computed(() => !!data.value?.locked)
const html = computed(() => (data.value ? renderMarkdown(data.value.content || data.value.preview || '') : ''))

async function load() {
  loading.value = true
  error.value = ''
  try {
    data.value = await api('/library/' + route.params.id)
  } catch (e) {
    error.value = e.message || '加载失败'
    data.value = null
  } finally {
    loading.value = false
  }
}

async function onDownload() {
  if (!doc.value || downloading.value) return
  downloading.value = true
  const ok = await downloadDoc({ ...doc.value, locked: locked.value }, router)
  if (ok) doc.value.downloads = (doc.value.downloads || 0) + 1
  if (ok || !locked.value) data.value = { ...data.value }
  downloading.value = false
}

function unlock() {
  toast('开通 VIP 即可阅读全文并下载')
  router.push('/vip')
}

onMounted(load)
watch(() => route.params.id, load)
</script>

<template>
  <div class="page">
    <div class="container">
      <router-link to="/library" class="back-link"><AppIcon name="chevronLeft" :size="16" /> 返回资料库</router-link>

      <div v-if="loading" class="page-loading"><span class="spinner"></span></div>

      <div v-else-if="error || !doc" class="empty-state">
        <div class="empty-icon"><AppIcon name="info" :size="28" /></div>
        <div class="empty-title">{{ error || '资料不存在' }}</div>
        <router-link to="/library" class="btn btn-primary">回资料库</router-link>
      </div>

      <div v-else class="doc-layout">
        <div class="doc-card">
          <div class="doc-head">
            <div style="min-width: 0">
              <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap; margin-bottom: 8px">
                <span class="pill"><SubjectIcon :subject="doc.subject" :size="16" /> {{ doc.subjectName }}</span>
                <span v-if="doc.vip" class="pill pill-gold"><AppIcon name="vip" :size="12" /> VIP 专享</span>
                <span v-else class="pill pill-ok">免费资料</span>
                <span style="font-size: 12px; color: var(--dim)">{{ doc.downloads }} 次下载</span>
              </div>
              <h1 style="font-size: 24px; font-weight: 900; line-height: 1.35">{{ doc.title }}</h1>
              <p style="font-size: 13.5px; color: var(--muted); margin-top: 5px; line-height: 1.65">{{ doc.desc }}</p>
            </div>
            <div style="display: flex; gap: 8px; flex-shrink: 0">
              <button
                class="btn"
                :class="locked ? 'btn-ghost' : 'btn-primary'"
                type="button"
                :disabled="downloading"
                @click="onDownload"
              >
                <AppIcon :name="locked ? 'lock' : 'download'" :size="16" />
                {{ downloading ? '准备中…' : locked ? 'VIP 解锁下载' : '下载 Markdown' }}
              </button>
            </div>
          </div>

          <div v-if="locked" class="doc-locked">
            <div class="doc-markdown" v-html="html"></div>
            <div class="doc-lock-overlay">
              <div class="vip-crown" style="width: 52px; height: 52px; border-radius: 15px">
                <AppIcon name="lock" :size="24" />
              </div>
              <b>VIP 专享资料</b>
              <p>本资料共完整版，开通 VIP 即可解锁在线阅读与 Markdown 下载。</p>
              <button class="btn btn-primary" type="button" @click="unlock">
                <AppIcon name="vip" :size="16" /> 开通 VIP 解锁
              </button>
            </div>
          </div>
          <div v-else class="doc-markdown" v-html="html"></div>
        </div>

        <div style="display: flex; justify-content: space-between; gap: 12px; margin-top: 16px; flex-wrap: wrap">
          <router-link to="/library" class="btn btn-ghost btn-sm"><AppIcon name="chevronLeft" :size="15" /> 返回资料库</router-link>
          <router-link to="/tools" class="btn btn-ghost btn-sm">公式速查工具 <AppIcon name="chevronRight" :size="15" /></router-link>
        </div>
      </div>
    </div>
  </div>
</template>
