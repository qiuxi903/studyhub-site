<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { api } from '../../../api'
import { toast } from '../../../store'
import AppIcon from '../../../components/AppIcon.vue'
import Modal from './Modal.vue'

// 公式速查管理：新建 / 编辑 / 删除 / 恢复内置。
const emit = defineEmits(['changed'])
const items = ref([])
const loading = ref(true)
const error = ref('')
const filter = reactive({ q: '', cat: '' })
const editing = ref(null)
const saving = ref(false)
const form = reactive({ id: '', category: '', name: '', expr: '', note: '' })

const categories = computed(() => [...new Set(items.value.map((r) => r.formula.category))])
const filtered = computed(() => {
  const k = filter.q.trim().toLowerCase()
  return items.value.filter((r) => (!filter.cat || r.formula.category === filter.cat) && (!k || `${r.formula.name} ${r.formula.expr} ${r.formula.note}`.toLowerCase().includes(k)))
})

async function load() {
  loading.value = true
  error.value = ''
  try {
    items.value = (await api('/admin/formulas')).items || []
  } catch (e) {
    error.value = e.message || '加载失败'
  } finally {
    loading.value = false
  }
}

function startNew() {
  Object.assign(form, { id: '', category: categories.value[0] || '', name: '', expr: '', note: '' })
  editing.value = { isNew: true }
}

function startEdit(row) {
  Object.assign(form, { id: row.formula.id, category: row.formula.category, name: row.formula.name, expr: row.formula.expr, note: row.formula.note || '' })
  editing.value = row
}

async function save() {
  if (saving.value) return
  saving.value = true
  try {
    const body = { id: form.id.trim(), category: form.category.trim(), name: form.name.trim(), expr: form.expr.trim(), note: form.note.trim() }
    if (editing.value.isNew) {
      await api('/admin/formulas', { method: 'POST', body })
      toast('公式已创建', 'ok')
    } else {
      await api('/admin/formulas/' + form.id, { method: 'PUT', body })
      toast('公式已保存', 'ok')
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
    await api('/admin/formulas/' + row.formula.id, { method: 'DELETE' })
    toast('公式已删除', 'ok')
    await load()
    emit('changed')
  } catch (e) {
    toast(e.message || '删除失败', 'error')
  }
}

async function restore(row) {
  try {
    await api(`/admin/formulas/${row.formula.id}/restore`, { method: 'POST' })
    toast('已恢复为内置公式', 'ok')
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
      <h2>公式 <span class="muted-text">共 {{ items.length }} 条</span></h2>
      <div class="adm-toolbar wrap">
        <label class="adm-search">
          <AppIcon name="search" :size="15" />
          <input v-model="filter.q" type="search" placeholder="搜索名称 / 表达式 / 说明" aria-label="搜索公式" />
        </label>
        <select v-model="filter.cat" class="input input-sm adm-select">
          <option value="">全部分类</option>
          <option v-for="c in categories" :key="c" :value="c">{{ c }}</option>
        </select>
        <button type="button" class="btn btn-primary btn-sm" @click="startNew"><AppIcon name="plus" :size="15" /> 新建公式</button>
      </div>
    </div>

    <div v-if="loading && !items.length" class="adm-empty small"><span class="spinner"></span></div>
    <div v-else-if="error" class="adm-empty"><AppIcon name="wifi" :size="26" /><p>{{ error }}</p><button class="btn btn-primary btn-sm" type="button" @click="load">重试</button></div>
    <div v-else-if="!filtered.length" class="adm-empty"><AppIcon name="sigma" :size="26" /><p>没有匹配的公式</p></div>

    <div v-else class="adm-table-wrap">
      <table class="adm-table">
        <thead>
          <tr>
            <th>分类</th>
            <th>名称</th>
            <th>表达式</th>
            <th>状态</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in filtered" :key="row.formula.id">
            <td><span class="adm-badge">{{ row.formula.category }}</span></td>
            <td><b>{{ row.formula.name }}</b><small class="adm-sub">{{ row.formula.id }}</small></td>
            <td class="mono adm-clamp">{{ row.formula.expr }}</td>
            <td>
              <span v-if="row.edited" class="adm-badge warn">已修改</span>
              <span v-if="!row.inBase" class="adm-badge">新建</span>
            </td>
            <td class="col-actions">
              <button type="button" class="btn btn-ghost btn-sm" @click="startEdit(row)">编辑</button>
              <button v-if="row.edited && row.inBase" type="button" class="btn btn-ghost btn-sm" @click="restore(row)">恢复内置</button>
              <button type="button" class="btn btn-danger btn-sm" @click="remove(row)">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <Modal :open="!!editing" :title="editing && editing.isNew ? '新建公式' : '编辑公式'" @close="editing = null">
      <div class="adm-form">
        <div class="adm-two-col">
          <label class="adm-field"><span>分类</span><input v-model="form.category" class="input" type="text" maxlength="20" list="formula-cats" /></label>
          <label class="adm-field"><span>名称</span><input v-model="form.name" class="input" type="text" maxlength="40" /></label>
        </div>
        <datalist id="formula-cats">
          <option v-for="c in categories" :key="c" :value="c" />
        </datalist>
        <label class="adm-field"><span>表达式</span><input v-model="form.expr" class="input mono" type="text" maxlength="200" /></label>
        <label class="adm-field"><span>说明</span><input v-model="form.note" class="input" type="text" maxlength="200" /></label>
      </div>
      <template #foot>
        <button type="button" class="btn btn-ghost" @click="editing = null">取消</button>
        <button type="button" class="btn btn-primary" :disabled="saving" @click="save">{{ saving ? '保存中…' : '保存' }}</button>
      </template>
    </Modal>
  </div>
</template>
