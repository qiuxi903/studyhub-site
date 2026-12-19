<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { api } from '../../../api'
import { toast } from '../../../store'
import AppIcon from '../../../components/AppIcon.vue'
import SubjectIcon from '../../../components/SubjectIcon.vue'
import Modal from './Modal.vue'

// 学科管理：新建 / 编辑 / 排序 / 删除；调整学科下知识点的分组与顺序。
const emit = defineEmits(['changed'])
const items = ref([])
const topics = ref([])
const loading = ref(true)
const error = ref('')
const editing = ref(null) // null 关闭；{ isNew: true } 新建；否则为被编辑的学科
const saving = ref(false)
const ordering = ref(null)
const form = reactive({ id: '', name: '', icon: '', color: '#5b8cff', intro: '', hidden: false })

const topicName = computed(() => {
  const m = {}
  for (const t of topics.value) m[t.id] = t.name
  return m
})

async function load() {
  loading.value = true
  error.value = ''
  try {
    const res = await api('/admin/subjects')
    items.value = res.items || []
    const all = await api('/admin/topics?size=200')
    topics.value = all.items || []
  } catch (e) {
    error.value = e.message || '加载失败'
  } finally {
    loading.value = false
  }
}

function startNew() {
  Object.assign(form, { id: '', name: '', icon: '', color: '#5b8cff', intro: '', hidden: false })
  editing.value = { isNew: true }
}

function startEdit(s) {
  Object.assign(form, { id: s.id, name: s.name, icon: s.icon, color: (s.color && s.color[0]) || '#5b8cff', intro: s.intro || '', hidden: !!s.hidden })
  editing.value = s
}

async function save() {
  if (saving.value) return
  if (!form.name.trim()) {
    toast('请填写学科名称')
    return
  }
  saving.value = true
  try {
    const cur = editing.value
    const body = { id: form.id.trim(), name: form.name.trim(), icon: form.icon.trim(), color: form.color, intro: form.intro, hidden: form.hidden }
    if (cur.isNew) {
      await api('/admin/subjects', { method: 'POST', body })
      toast('学科已创建', 'ok')
    } else {
      await api('/admin/subjects/' + cur.id, { method: 'PUT', body: { ...body, topics: cur.topics, extra: cur.extra } })
      toast('学科已保存', 'ok')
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

async function remove(s) {
  try {
    await api('/admin/subjects/' + s.id, { method: 'DELETE' })
    toast('学科已删除', 'ok')
    await load()
    emit('changed')
  } catch (e) {
    toast(e.message || '删除失败', 'error')
  }
}

async function restore(s) {
  try {
    await api(`/admin/subjects/${s.id}/restore`, { method: 'POST' })
    toast('已恢复为内置内容', 'ok')
    await load()
    emit('changed')
  } catch (e) {
    toast(e.message || '恢复失败', 'error')
  }
}

async function move(i, dir) {
  const ids = items.value.map((x) => x.id)
  const j = i + dir
  if (j < 0 || j >= ids.length) return
  ;[ids[i], ids[j]] = [ids[j], ids[i]]
  items.value = ids.map((id) => items.value.find((x) => x.id === id))
  try {
    await api('/admin/subjects/order', { method: 'POST', body: { ids } })
  } catch (e) {
    toast(e.message || '排序保存失败', 'error')
    load()
  }
}

// ---- 知识点分组与顺序 ----
const order = reactive({ topics: [], extra: [], pick: '' })

function openOrder(s) {
  order.topics = [...(s.topics || [])]
  order.extra = [...(s.extra || [])]
  order.pick = ''
  ordering.value = s
}

// 属于该学科、但还没被放进任何分组的知识点
const unassigned = computed(() => {
  if (!ordering.value) return []
  const used = new Set([...order.topics, ...order.extra])
  return topics.value.filter((t) => t.subject === ordering.value.id && !used.has(t.id))
})

function shift(list, i, dir) {
  const j = i + dir
  if (j < 0 || j >= list.length) return
  ;[list[i], list[j]] = [list[j], list[i]]
}

function addToList(list) {
  if (!order.pick) return
  list.push(order.pick)
  order.pick = ''
}

function moveBetween(from, to, id) {
  const i = from.indexOf(id)
  if (i >= 0) {
    from.splice(i, 1)
    to.push(id)
  }
}

async function saveOrder() {
  try {
    await api('/admin/topics/order', { method: 'POST', body: { subject: ordering.value.id, topics: order.topics, extra: order.extra } })
    toast('知识点顺序已保存', 'ok')
    ordering.value = null
    await load()
  } catch (e) {
    toast(e.message || '保存失败', 'error')
  }
}

onMounted(load)
</script>

<template>
  <div class="adm-card">
    <div class="adm-card-head">
      <h2>学科 <span class="muted-text">共 {{ items.length }} 个</span></h2>
      <button type="button" class="btn btn-primary btn-sm" @click="startNew"><AppIcon name="plus" :size="15" /> 新建学科</button>
    </div>

    <div v-if="loading" class="adm-empty small"><span class="spinner"></span></div>
    <div v-else-if="error" class="adm-empty"><AppIcon name="wifi" :size="26" /><p>{{ error }}</p><button class="btn btn-primary btn-sm" type="button" @click="load">重试</button></div>

    <div v-else class="adm-table-wrap">
      <table class="adm-table">
        <thead>
          <tr>
            <th>学科</th>
            <th>ID</th>
            <th class="num">知识点</th>
            <th>状态</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(s, i) in items" :key="s.id">
            <td>
              <span class="adm-entity"><SubjectIcon :subject="s.id" :size="26" /><b>{{ s.name }}</b><small class="adm-clamp">{{ s.intro }}</small></span>
            </td>
            <td class="mono">{{ s.id }}</td>
            <td class="num">{{ s.topicCount }}</td>
            <td>
              <span v-if="s.hidden" class="adm-badge bad">已隐藏</span>
              <span v-if="s.edited" class="adm-badge warn">已修改</span>
              <span v-if="!s.inBase" class="adm-badge">新建</span>
            </td>
            <td class="col-actions">
              <button type="button" class="icon-btn" aria-label="上移" @click="move(i, -1)"><AppIcon name="chevronUp" :size="16" /></button>
              <button type="button" class="icon-btn" aria-label="下移" @click="move(i, 1)"><AppIcon name="chevronDown" :size="16" /></button>
              <button type="button" class="btn btn-ghost btn-sm" @click="openOrder(s)">排序知识点</button>
              <button type="button" class="btn btn-ghost btn-sm" @click="startEdit(s)">编辑</button>
              <button v-if="s.edited && s.inBase" type="button" class="btn btn-ghost btn-sm" @click="restore(s)">恢复内置</button>
              <button type="button" class="btn btn-danger btn-sm" :disabled="s.topicCount > 0" :title="s.topicCount > 0 ? '请先移走该学科下的知识点' : ''" @click="remove(s)">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <Modal :open="!!editing" :title="editing && editing.isNew ? '新建学科' : '编辑学科'" @close="editing = null">
      <div class="adm-form">
        <label class="adm-field"><span>学科 ID</span>
          <input v-model="form.id" class="input" type="text" maxlength="30" :disabled="editing && !editing.isNew" placeholder="留空自动生成；小写字母 / 数字 / 短横线" />
        </label>
        <label class="adm-field"><span>名称</span><input v-model="form.name" class="input" type="text" maxlength="12" /></label>
        <label class="adm-field"><span>图标名</span><input v-model="form.icon" class="input" type="text" maxlength="30" /></label>
        <label class="adm-field"><span>主题色</span><input v-model="form.color" class="input" type="text" maxlength="9" placeholder="#5b8cff" /></label>
        <label class="adm-field"><span>简介</span><textarea v-model="form.intro" class="input" rows="2" maxlength="120"></textarea></label>
        <label class="adm-check"><input v-model="form.hidden" type="checkbox" /> 隐藏该学科（前台不显示）</label>
      </div>
      <template #foot>
        <button type="button" class="btn btn-ghost" @click="editing = null">取消</button>
        <button type="button" class="btn btn-primary" :disabled="saving" @click="save">{{ saving ? '保存中…' : '保存' }}</button>
      </template>
    </Modal>

    <Modal :open="!!ordering" :title="ordering ? `排序 · ${ordering.name}` : ''" wide @close="ordering = null">
      <div v-if="ordering" class="adm-two-col">
        <div>
          <h4 class="adm-sub-title">主词条（首页第一行）</h4>
          <div v-for="(id, i) in order.topics" :key="id" class="adm-order-row">
            <span class="adm-order-name">{{ topicName[id] || id }}</span>
            <button type="button" class="icon-btn" aria-label="上移" @click="shift(order.topics, i, -1)"><AppIcon name="chevronUp" :size="14" /></button>
            <button type="button" class="icon-btn" aria-label="下移" @click="shift(order.topics, i, 1)"><AppIcon name="chevronDown" :size="14" /></button>
            <button type="button" class="btn btn-ghost btn-sm" @click="moveBetween(order.topics, order.extra, id)">移到拓展</button>
            <button type="button" class="icon-btn" aria-label="移出" @click="order.topics.splice(i, 1)"><AppIcon name="close" :size="14" /></button>
          </div>
        </div>
        <div>
          <h4 class="adm-sub-title">拓展词条（首页专题区）</h4>
          <div v-for="(id, i) in order.extra" :key="id" class="adm-order-row">
            <span class="adm-order-name">{{ topicName[id] || id }}</span>
            <button type="button" class="icon-btn" aria-label="上移" @click="shift(order.extra, i, -1)"><AppIcon name="chevronUp" :size="14" /></button>
            <button type="button" class="icon-btn" aria-label="下移" @click="shift(order.extra, i, 1)"><AppIcon name="chevronDown" :size="14" /></button>
            <button type="button" class="btn btn-ghost btn-sm" @click="moveBetween(order.extra, order.topics, id)">移到主词条</button>
            <button type="button" class="icon-btn" aria-label="移出" @click="order.extra.splice(i, 1)"><AppIcon name="close" :size="14" /></button>
          </div>
        </div>
      </div>
      <div v-if="ordering" class="adm-action-row" style="margin-top: 14px">
        <select v-model="order.pick" class="input input-sm adm-select">
          <option value="">加入未分组的知识点…</option>
          <option v-for="t in unassigned" :key="t.id" :value="t.id">{{ t.name }}</option>
        </select>
        <button type="button" class="btn btn-ghost btn-sm" :disabled="!order.pick" @click="addToList(order.topics)">加入主词条</button>
        <button type="button" class="btn btn-ghost btn-sm" :disabled="!order.pick" @click="addToList(order.extra)">加入拓展</button>
      </div>
      <template #foot>
        <button type="button" class="btn btn-ghost" @click="ordering = null">取消</button>
        <button type="button" class="btn btn-primary" @click="saveOrder">保存顺序</button>
      </template>
    </Modal>
  </div>
</template>
