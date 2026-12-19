<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api'
import { state, toast } from '../store'
import AppIcon from '../components/AppIcon.vue'
import SubjectIcon from '../components/SubjectIcon.vue'
import { downloadDoc } from '../download'

const router = useRouter()
const docs = ref([])
const loading = ref(true)
const error = ref('')
const filter = ref('all')
const downloading = ref('')

const filtered = computed(() => {
  if (filter.value === 'free') return docs.value.filter((d) => !d.vip)
  if (filter.value === 'vip') return docs.value.filter((d) => d.vip)
  return docs.value
})

async function load() {
  loading.value = true
  error.value = ''
  try {
    const res = await api('/library')
    docs.value = res.docs || []
  } catch (e) {
    error.value = e.message || '资料库加载失败'
  } finally {
    loading.value = false
  }
}

async function onDownload(doc) {
  if (downloading.value) return
  downloading.value = doc.id
  const ok = await downloadDoc(doc, router)
  if (ok) doc.downloads = (doc.downloads || 0) + 1
  downloading.value = ''
}

function goVip() {
  router.push('/vip')
}

onMounted(load)
</script>

<template>
  <div class="page">
    <div class="container">
      <section class="page-hero">
        <div class="page-hero-inner">
          <span class="page-kicker"><AppIcon name="folder" :size="13" /> 学习资料</span>
          <h1 class="page-title">资料库</h1>
          <p class="page-desc">公式速查、文言实词、高频词汇、必背方程式与作文素材——可在线阅读，也可一键下载 Markdown 打印复习。</p>
        </div>
      </section>

      <div v-if="!state.user || !state.user.vipActive" class="library-vip-tip">
        <div style="display: flex; align-items: center; gap: 10px">
          <span class="pill pill-gold"><AppIcon name="vip" :size="13" /> VIP 专享</span>
          <span>开通 VIP 即可解锁全部资料在线阅读与下载</span>
        </div>
        <button class="btn btn-primary btn-sm" type="button" @click="goVip">去开通</button>
      </div>
      <div v-else class="library-vip-tip" style="border-color: rgba(45, 212, 167, 0.3); background: rgba(45, 212, 167, 0.06)">
        <div style="display: flex; align-items: center; gap: 10px">
          <span class="pill pill-ok"><AppIcon name="check" :size="13" /> VIP 已生效</span>
          <span>全部资料已解锁，可在线阅读与下载</span>
        </div>
        <router-link to="/vip" class="btn btn-ghost btn-sm">会员中心</router-link>
      </div>

      <div class="library-filter">
        <div class="chip-row">
          <button type="button" class="chip" :class="{ active: filter === 'all' }" @click="filter = 'all'">全部资料</button>
          <button type="button" class="chip" :class="{ active: filter === 'free' }" @click="filter = 'free'">免费</button>
          <button type="button" class="chip" :class="{ active: filter === 'vip' }" @click="filter = 'vip'">VIP 专享</button>
        </div>
        <span style="font-size: 13px; color: var(--muted)">共 {{ filtered.length }} 份资料</span>
      </div>

      <div v-if="loading" class="page-loading" style="min-height: 28vh"><span class="spinner"></span></div>

      <div v-else-if="error" class="empty-state">
        <div class="empty-icon"><AppIcon name="wifi" :size="28" /></div>
        <div class="empty-title">{{ error }}</div>
        <button class="btn btn-primary" type="button" @click="load">重试</button>
      </div>

      <div v-else-if="!filtered.length" class="empty-state">
        <div class="empty-icon"><AppIcon name="folder" :size="28" /></div>
        <div class="empty-title">该分类下暂无资料</div>
      </div>

      <div v-else class="library-grid">
        <article v-for="doc in filtered" :key="doc.id" class="library-card">
          <div class="library-card-top">
            <SubjectIcon :subject="doc.subject" :size="46" />
            <span v-if="doc.vip" class="pill pill-gold"><AppIcon name="vip" :size="12" /> VIP 专享</span>
            <span v-else class="pill pill-ok">免费</span>
          </div>
          <h3 class="library-title">{{ doc.title }}</h3>
          <p class="library-desc">{{ doc.desc }}</p>
          <div class="library-meta">
            <span class="pill">{{ doc.subjectName }}</span>
            <span><AppIcon name="download" :size="13" style="display: inline; vertical-align: -2px" /> {{ doc.downloads }} 次下载</span>
            <span v-if="doc.locked" style="color: var(--gold)"><AppIcon name="lock" :size="13" style="display: inline; vertical-align: -2px" /> 未解锁</span>
          </div>
          <div class="library-actions">
            <router-link :to="'/library/' + doc.id" class="btn btn-ghost btn-sm">
              <AppIcon name="book" :size="15" /> 在线阅读
            </router-link>
            <button
              class="btn btn-sm"
              :class="doc.locked ? 'btn-ghost' : 'btn-primary'"
              type="button"
              :disabled="downloading === doc.id"
              @click="onDownload(doc)"
            >
              <AppIcon :name="doc.locked ? 'lock' : 'download'" :size="15" />
              {{ downloading === doc.id ? '准备中…' : doc.locked ? 'VIP 解锁' : '下载' }}
            </button>
          </div>
        </article>
      </div>
    </div>
  </div>
</template>

<style scoped>
.library-vip-tip {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  padding: 12px 16px;
  border-radius: 14px;
  background: rgba(245, 196, 81, 0.07);
  border: 1px solid rgba(245, 196, 81, 0.28);
  font-size: 13.5px;
  color: var(--text-2);
  margin-bottom: 16px;
}
</style>
