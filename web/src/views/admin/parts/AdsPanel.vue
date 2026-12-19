<script setup>
import { onMounted, reactive, ref } from 'vue'
import { api } from '../../../api'
import { toast } from '../../../store'
import AppIcon from '../../../components/AppIcon.vue'
import Modal from './Modal.vue'

// 广告位（首页专题推荐）管理：改文案 / 链接 / 学科 / 左右侧 / 隐藏，调整顺序，查看曝光与点击。
const emit = defineEmits(['changed'])
const items = ref([])
const subjects = ref([])
const loading = ref(true)
const error = ref('')
const editing = ref(null)
const saving = ref(false)
const form = reactive({ title: '', subtitle: '', link: '', subject: '', side: 'left', hidden: false })

async function load() {
  loading.value = true
  error.value = ''
  try {
    items.value = (await api('/admin/ads')).items || []
    if (!subjects.value.length) subjects.value = (await api('/admin/subjects')).items || []
  } catch (e) {
    error.value = e.message || '加载失败'
  } finally {
    loading.value = false
  }
}

function subjectName(id) {
  const s = subjects.value.find((x) => x.id === id)
  return s ? s.name : id || '全部'
}

function startEdit(row) {
  Object.assign(form, { title: row.ad.title, subtitle: row.ad.subtitle || '', link: row.ad.link || '', subject: row.ad.subject || '', side: row.ad.side === 'right' ? 'right' : 'left', hidden: !!row.ad.hidden })
  editing.value = row
}

async function save() {
  if (saving.value) return
  saving.value = true
  try {
    await api('/admin/ads/' + editing.value.ad.id, { method: 'PUT', body: { ...form } })
    toast('广告位已保存', 'ok')
    editing.value = null
    await load()
    emit('changed')
  } catch (e) {
    toast(e.message || '保存失败', 'error')
  } finally {
    saving.value = false
  }
}

async function move(i, dir) {
  const ids = items.value.map((x) => x.ad.id)
  const j = i + dir
  if (j < 0 || j >= ids.length) return
  ;[ids[i], ids[j]] = [ids[j], ids[i]]
  items.value = ids.map((id) => items.value.find((x) => x.ad.id === id))
  try {
    await api('/admin/ads/order', { method: 'POST', body: { ids } })
  } catch (e) {
    toast(e.message || '排序保存失败', 'error')
    load()
  }
}

function rate(row) {
  const s = row.stats || {}
  return s.impressions ? Math.round((s.clicks / s.impressions) * 1000) / 10 : 0
}

onMounted(load)
</script>

<template>
  <div class="adm-card">
    <div class="adm-card-head">
      <h2>广告位 <span class="muted-text">共 {{ items.length }} 个</span></h2>
    </div>

    <div v-if="loading && !items.length" class="adm-empty small"><span class="spinner"></span></div>
    <div v-else-if="error" class="adm-empty"><AppIcon name="wifi" :size="26" /><p>{{ error }}</p><button class="btn btn-primary btn-sm" type="button" @click="load">重试</button></div>

    <div v-else class="adm-table-wrap">
      <table class="adm-table">
        <thead>
          <tr>
            <th></th>
            <th>广告位</th>
            <th>展示</th>
            <th class="num">曝光</th>
            <th class="num">点击</th>
            <th class="num">点击率</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(row, i) in items" :key="row.ad.id">
            <td class="col-thumb"><img :src="row.ad.poster" alt="" loading="lazy" /></td>
            <td>
              <span class="adm-entity"><b>{{ row.ad.title }}</b><small class="adm-clamp">{{ row.ad.subtitle }} · {{ row.ad.id }}</small></span>
            </td>
            <td>{{ subjectName(row.ad.subject) }}<small class="adm-sub">{{ row.ad.side === 'right' ? '右侧' : '左侧' }}<template v-if="row.ad.hidden"> · 已隐藏</template></small></td>
            <td class="num">{{ (row.stats || {}).impressions || 0 }}</td>
            <td class="num">{{ (row.stats || {}).clicks || 0 }}</td>
            <td class="num">{{ rate(row) }}%</td>
            <td class="col-actions">
              <button type="button" class="icon-btn" aria-label="上移" @click="move(i, -1)"><AppIcon name="chevronUp" :size="16" /></button>
              <button type="button" class="icon-btn" aria-label="下移" @click="move(i, 1)"><AppIcon name="chevronDown" :size="16" /></button>
              <button type="button" class="btn btn-ghost btn-sm" @click="startEdit(row)">编辑</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <Modal :open="!!editing" title="编辑广告位" @close="editing = null">
      <div class="adm-form">
        <div class="adm-two-col">
          <label class="adm-field"><span>标题</span><input v-model="form.title" class="input" type="text" maxlength="20" /></label>
          <label class="adm-field"><span>副标题</span><input v-model="form.subtitle" class="input" type="text" maxlength="30" /></label>
        </div>
        <label class="adm-field"><span>点击跳转（站内路径，如 /c/grade3）</span><input v-model="form.link" class="input" type="text" maxlength="200" /></label>
        <div class="adm-two-col">
          <label class="adm-field"><span>对应学科（随首页滚动切换创意）</span>
            <select v-model="form.subject" class="input adm-select">
              <option value="">不限定</option>
              <option v-for="s in subjects" :key="s.id" :value="s.id">{{ s.name }}</option>
            </select>
          </label>
          <label class="adm-field"><span>展示位置</span>
            <select v-model="form.side" class="input adm-select">
              <option value="left">左侧</option>
              <option value="right">右侧</option>
            </select>
          </label>
        </div>
        <label class="adm-check"><input v-model="form.hidden" type="checkbox" /> 隐藏该广告位</label>
      </div>
      <template #foot>
        <button type="button" class="btn btn-ghost" @click="editing = null">取消</button>
        <button type="button" class="btn btn-primary" :disabled="saving" @click="save">{{ saving ? '保存中…' : '保存' }}</button>
      </template>
    </Modal>
  </div>
</template>
