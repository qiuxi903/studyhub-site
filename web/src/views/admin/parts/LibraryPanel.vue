<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { api } from '../../../api'
import { toast } from '../../../store'
import { renderMarkdown } from '../../../utils'
import AppIcon from '../../../components/AppIcon.vue'
import SubjectIcon from '../../../components/SubjectIcon.vue'
import Modal from './Modal.vue'

// 资料库管理：新建 / 编辑（Markdown 正文）/ 隐藏 / 删除 / 恢复内置。
const emit = defineEmits(['changed'])
const items = ref([])
const subjects = ref([])
const loading = ref(true)
const error = ref('')
const filter = reactive({ q: '', subject: '' })
const editing = ref(null)
const saving = ref(false)
const preview = ref(false)
const form = reactive({ id: '', title: '', subject: '', desc: '', vip: false, hidden: false, content: '' })

const filtered = computed(() => {
  const k = filter.q.trim().toLowerCase()
  return items.value.filter((r) => (!filter.subject || r.doc.subject === filter.subject) && (!k || `${r.doc.title} ${r.doc.desc} ${r.doc.id}`.toLowerCase().includes(k)))
})
const previewHtml = computed(() => (preview.value && form.content ? renderMarkdown(form.content) : ''))
const subjectName = computed(() => {
  const m = {}
  for (const s of subjects.value) m[s.id] = s.name
  return (id) => m[id] || id
})

async function load() {
  loading.value = true
  error.value = ''
  try {
    items.value = (await api('/admin/library')).items || []
    if (!subjects.value.length) subjects.value = (await api('/admin/subjects')).items || []
  } catch (e) {
    error.value = e.message || '加载失败'
  } finally {
    loading.value = false
  }
}

function startNew() {
  Object.assign(form, { id: '', title: '', subject: subjects.value[0] ? subjects.value[0].id : '', desc: '', vip: false, hidden: false, content: '# 标题\n\n在这里用 Markdown 编写资料正文…' })
  preview.value = false
  editing.value = { isNew: true }
}

function startEdit(row) {
  Object.assign(form, {
    id: row.doc.id, title: row.doc.title, subject: row.doc.subject, desc: row.doc.desc || '', vip: !!row.doc.vip, hidden: !!row.doc.hidden, content: row.content || '',
  })
  preview.value = false
  editing.value = row
}

async function save() {
  if (saving.value) return
  saving.value = true
  try {
    const body = { id: form.id.trim(), title: form.title.trim(), subject: form.subject, desc: form.desc.trim(), vip: form.vip, hidden: form.hidden, content: form.content }
    if (editing.value.isNew) {
      await api('/admin/library', { method: 'POST', body })
      toast('资料已创建', 'ok')
    } else {
      await api('/admin/library/' + form.id, { method: 'PUT', body })
      toast('资料已保存', 'ok')
    }
    editing.value = null
    await load()
    emit('changed')
  } catch (e) {
    toast(e.message || '保存失败', 'error')
  } finally {
    saving.value = false
  }
}

async function remove(row) {
  try {
    await api('/admin/library/' + row.doc.id, { method: 'DELETE' })
    toast('资料已删除', 'ok')
    await load()
    emit('changed')
  } catch (e) {
    toast(e.message || '删除失败', 'error')
  }
}

async function restore(row) {
  try {
    await api(`/admin/library/${row.doc.id}/restore`, { method: 'POST' })
    toast('已恢复为内置资料', 'ok')
    await load()
    emit('changed')
  } catch (e) {
    toast(e.message || '恢复失败', 'error')
  }
}

onMounted(load)
</script>

<template>
  <div class="adm-card">
    <div class="adm-card-head">
      <h2>资料 <span class="muted-text">共 {{ items.length }} 份</span></h2>
      <div class="adm-toolbar wrap">
        <label class="adm-search">
          <AppIcon name="search" :size="15" />
          <input v-model="filter.q" type="search" placeholder="搜索标题 / 简介 / ID" aria-label="搜索资料" />
        </label>
        <select v-model="filter.subject" class="input input-sm adm-select">
          <option value="">全部学科</option>
          <option v-for="s in subjects" :key="s.id" :value="s.id">{{ s.name }}</option>
        </select>
        <button type="button" class="btn btn-primary btn-sm" @click="startNew"><AppIcon name="plus" :size="15" /> 新建资料</button>
      </div>
    </div>

    <div v-if="loading && !items.length" class="adm-empty small"><span class="spinner"></span></div>
    <div v-else-if="error" class="adm-empty"><AppIcon name="wifi" :size="26" /><p>{{ error }}</p><button class="btn btn-primary btn-sm" type="button" @click="load">重试</button></div>
    <div v-else-if="!filtered.length" class="adm-empty"><AppIcon name="folder" :size="26" /><p>没有匹配的资料</p></div>

    <div v-else class="adm-table-wrap">
      <table class="adm-table">
        <thead>
          <tr>
            <th>资料</th>
            <th class="num">下载</th>
            <th>状态</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in filtered" :key="row.doc.id">
            <td>
              <span class="adm-entity">
                <SubjectIcon :subject="row.doc.subject" :size="24" />
                <b>{{ row.doc.title }}</b>
                <small class="adm-clamp">{{ subjectName(row.doc.subject) }} · {{ row.doc.id }} · {{ row.doc.desc }}</small>
              </span>
            </td>
            <td class="num">{{ row.downloads }}</td>
            <td>
              <span v-if="row.doc.hidden" class="adm-badge bad">已隐藏</span>
              <span v-if="row.doc.vip" class="adm-badge gold">VIP</span>
              <span v-if="row.edited" class="adm-badge warn">已修改</span>
              <span v-if="!row.inBase" class="adm-badge">新建</span>
            </td>
            <td class="col-actions">
              <router-link :to="'/library/' + row.doc.id" class="btn btn-ghost btn-sm" target="_blank">预览</router-link>
              <button type="button" class="btn btn-ghost btn-sm" @click="startEdit(row)">编辑</button>
              <button v-if="row.edited && row.inBase" type="button" class="btn btn-ghost btn-sm" @click="restore(row)">恢复内置</button>
              <button type="button" class="btn btn-danger btn-sm" @click="remove(row)">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <Modal :open="!!editing" :title="editing && editing.isNew ? '新建资料' : '编辑资料'" wide @close="editing = null">
      <div class="adm-form">
        <div class="adm-two-col">
          <label class="adm-field"><span>标题</span><input v-model="form.title" class="input" type="text" maxlength="60" /></label>
          <label class="adm-field"><span>学科</span>
            <select v-model="form.subject" class="input adm-select">
              <option v-for="s in subjects" :key="s.id" :value="s.id">{{ s.name }}</option>
            </select>
          </label>
        </div>
        <label class="adm-field"><span>简介</span><input v-model="form.desc" class="input" type="text" maxlength="200" /></label>
        <div class="adm-check-row">
          <label class="adm-check"><input v-model="form.vip" type="checkbox" /> VIP 专属资料</label>
          <label class="adm-check"><input v-model="form.hidden" type="checkbox" /> 隐藏</label>
          <div class="segmented" style="margin-left: auto">
            <button type="button" :class="{ active: !preview }" @click="preview = false">编辑</button>
            <button type="button" :class="{ active: preview }" @click="preview = true">预览</button>
          </div>
        </div>
        <textarea v-if="!preview" v-model="form.content" class="input mono adm-editor" rows="14" placeholder="Markdown 正文"></textarea>
        <div v-else class="about-md adm-editor-preview"><div v-if="previewHtml" v-html="previewHtml"></div><p v-else class="muted-text">没有内容可预览</p></div>
      </div>
      <template #foot>
        <button type="button" class="btn btn-ghost" @click="editing = null">取消</button>
        <button type="button" class="btn btn-primary" :disabled="saving" @click="save">{{ saving ? '保存中…' : '保存' }}</button>
      </template>
    </Modal>
  </div>
</template>
