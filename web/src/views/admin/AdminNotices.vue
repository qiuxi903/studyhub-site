<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { api } from '../../api'
import { toast } from '../../store'
import AppIcon from '../../components/AppIcon.vue'
import Modal from './parts/Modal.vue'
import { fmtDateTime } from '../../utils'

// 公告与消息：公告（横幅 / 弹窗，可定时、可置顶）+ 站内信（发给指定用户或全体广播）。
const tab = ref('ann')
const anns = ref([])
const msgs = ref([])
const msgTotal = ref(0)
const loading = ref(false)
const error = ref('')
const saving = ref(false)
const editing = ref(null)

const annForm = reactive({ title: '', content: '', mode: 'bar', pinned: false, active: true, startAt: '', endAt: '' })
const msgForm = reactive({ broadcast: true, q: '', userIds: [], title: '', content: '' })
const users = ref([])

const pickedNames = computed(() =>
  msgForm.userIds.map((id) => {
    const u = users.value.find((x) => x.id === id)
    return u ? u.nickname : id
  })
)

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [a, m, u] = await Promise.all([api('/admin/announcements'), api('/admin/messages'), api('/admin/users?size=200')])
    anns.value = a.items || []
    msgs.value = m.items || []
    msgTotal.value = m.total || 0
    users.value = (u.items || []).filter((x) => !x.banned)
  } catch (e) {
    error.value = e.message || '加载失败'
  } finally {
    loading.value = false
  }
}

// ---- 公告 ----
function startNewAnn() {
  Object.assign(annForm, { title: '', content: '', mode: 'bar', pinned: false, active: true, startAt: '', endAt: '' })
  editing.value = { isNew: true }
}

function startEditAnn(a) {
  Object.assign(annForm, {
    title: a.title, content: a.content, mode: a.mode || 'bar', pinned: !!a.pinned, active: a.active !== false,
    startAt: a.startAt && !a.startAt.startsWith('0001') ? a.startAt.slice(0, 16) : '',
    endAt: a.endAt && !a.endAt.startsWith('0001') ? a.endAt.slice(0, 16) : '',
  })
  editing.value = a
}

async function saveAnn() {
  if (saving.value) return
  if (!annForm.title.trim() || !annForm.content.trim()) {
    toast('请填写公告标题和内容')
    return
  }
  saving.value = true
  try {
    const body = {
      title: annForm.title.trim(), content: annForm.content.trim(), mode: annForm.mode, pinned: annForm.pinned, active: annForm.active,
      startAt: annForm.startAt ? new Date(annForm.startAt).toISOString() : '0001-01-01T00:00:00Z',
      endAt: annForm.endAt ? new Date(annForm.endAt).toISOString() : '0001-01-01T00:00:00Z',
    }
    if (editing.value.isNew) await api('/admin/announcements', { method: 'POST', body })
    else await api('/admin/announcements/' + editing.value.id, { method: 'PUT', body })
    toast('公告已保存，已立即生效', 'ok')
    editing.value = null
    await load()
  } catch (e) {
    toast(e.message || '保存失败', 'error')
  } finally {
    saving.value = false
  }
}

async function removeAnn(a) {
  try {
    await api('/admin/announcements/' + a.id, { method: 'DELETE' })
    toast('公告已删除', 'ok')
    await load()
  } catch (e) {
    toast(e.message || '删除失败', 'error')
  }
}

// ---- 站内信 ----
async function searchUsers() {
  try {
    const res = await api('/admin/users?size=20&q=' + encodeURIComponent(msgForm.q))
    users.value = res.items || []
  } catch {
    /* ignore */
  }
}

function toggleUser(id) {
  const i = msgForm.userIds.indexOf(id)
  if (i >= 0) msgForm.userIds.splice(i, 1)
  else msgForm.userIds.push(id)
}

async function sendMsg() {
  if (saving.value) return
  if (!msgForm.title.trim() || !msgForm.content.trim()) {
    toast('请填写站内信标题和内容')
    return
  }
  if (!msgForm.broadcast && !msgForm.userIds.length) {
    toast('请选择接收用户，或改为全体广播')
    return
  }
  saving.value = true
  try {
    const res = await api('/admin/messages', { method: 'POST', body: { broadcast: msgForm.broadcast, userIds: msgForm.userIds, title: msgForm.title.trim(), content: msgForm.content.trim() } })
    toast(`站内信已发送${msgForm.broadcast ? '' : `给 ${res.count} 位用户`}`, 'ok')
    msgForm.title = ''
    msgForm.content = ''
    msgForm.userIds = []
    await load()
  } catch (e) {
    toast(e.message || '发送失败', 'error')
  } finally {
    saving.value = false
  }
}

async function removeMsg(m) {
  try {
    await api('/admin/messages/' + m.id, { method: 'DELETE' })
    toast('站内信已删除', 'ok')
    await load()
  } catch (e) {
    toast(e.message || '删除失败', 'error')
  }
}

function stateOf(a) {
  const now = Date.now()
  if (!a.active) return { label: '已停用', cls: '' }
  if (a.startAt && !a.startAt.startsWith('0001') && new Date(a.startAt).getTime() > now) return { label: '待生效', cls: 'warn' }
  if (a.endAt && !a.endAt.startsWith('0001') && new Date(a.endAt).getTime() < now) return { label: '已过期', cls: 'bad' }
  return { label: '展示中', cls: 'ok' }
}

onMounted(load)
</script>

<template>
  <div>
    <div class="adm-tabs" role="tablist">
      <button type="button" :class="{ active: tab === 'ann' }" @click="tab = 'ann'"><AppIcon name="megaphone" :size="15" /> 公告</button>
      <button type="button" :class="{ active: tab === 'msg' }" @click="tab = 'msg'"><AppIcon name="inbox" :size="15" /> 站内信</button>
    </div>

    <div v-if="loading && !anns.length && !msgs.length" class="adm-empty"><span class="spinner"></span></div>
    <div v-else-if="error" class="adm-empty"><AppIcon name="wifi" :size="26" /><p>{{ error }}</p><button class="btn btn-primary btn-sm" type="button" @click="load">重试</button></div>

    <!-- 公告 -->
    <template v-else-if="tab === 'ann'">
      <div class="adm-card">
        <div class="adm-card-head">
          <h2>公告 <span class="muted-text">横幅显示在页头下方，弹窗在用户首次进入时展示</span></h2>
          <button type="button" class="btn btn-primary btn-sm" @click="startNewAnn"><AppIcon name="plus" :size="15" /> 新建公告</button>
        </div>
        <div v-if="!anns.length" class="adm-empty"><AppIcon name="megaphone" :size="26" /><p>还没有公告</p></div>
        <div v-for="a in anns" :key="a.id" class="adm-feed">
          <span class="c-avatar" :style="{ background: a.mode === 'popup' ? 'rgba(245,196,81,0.2)' : 'rgba(91,140,255,0.2)', color: a.mode === 'popup' ? '#f5c451' : '#a9c1ff' }">
            <AppIcon :name="a.mode === 'popup' ? 'megaphone' : 'bell'" :size="17" />
          </span>
          <div class="adm-feed-main">
            <div class="adm-feed-head">
              <b>{{ a.title }}</b>
              <span class="adm-badge" :class="stateOf(a).cls">{{ stateOf(a).label }}</span>
              <span class="adm-badge">{{ a.mode === 'popup' ? '弹窗' : '横幅' }}</span>
              <span v-if="a.pinned" class="adm-badge accent">置顶</span>
              <span class="muted-text">{{ fmtDateTime(a.updatedAt || a.createdAt) }}</span>
            </div>
            <div class="adm-feed-text">{{ a.content }}</div>
            <div class="adm-feed-actions">
              <button type="button" class="btn btn-ghost btn-sm" @click="startEditAnn(a)">编辑</button>
              <button type="button" class="btn btn-danger btn-sm" @click="removeAnn(a)">删除</button>
            </div>
          </div>
        </div>
      </div>

      <Modal :open="!!editing" :title="editing && editing.isNew ? '新建公告' : '编辑公告'" @close="editing = null">
        <div class="adm-form">
          <label class="adm-field"><span>标题</span><input v-model="annForm.title" class="input" type="text" maxlength="60" /></label>
          <label class="adm-field"><span>内容</span><textarea v-model="annForm.content" class="input" rows="4" maxlength="500"></textarea></label>
          <div class="adm-field">
            <span>展示方式</span>
            <div class="chip-row">
              <button type="button" class="chip" :class="{ active: annForm.mode === 'bar' }" @click="annForm.mode = 'bar'">顶部横幅（常驻，可关闭）</button>
              <button type="button" class="chip" :class="{ active: annForm.mode === 'popup' }" @click="annForm.mode = 'popup'">弹窗（每个用户只弹一次）</button>
            </div>
          </div>
          <div class="adm-two-col">
            <label class="adm-field"><span>开始时间（选填）</span><input v-model="annForm.startAt" class="input" type="datetime-local" /></label>
            <label class="adm-field"><span>结束时间（选填）</span><input v-model="annForm.endAt" class="input" type="datetime-local" /></label>
          </div>
          <div class="adm-check-row">
            <label class="adm-check"><input v-model="annForm.active" type="checkbox" /> 启用</label>
            <label class="adm-check"><input v-model="annForm.pinned" type="checkbox" /> 置顶（多条公告时优先展示）</label>
          </div>
        </div>
        <template #foot>
          <button type="button" class="btn btn-ghost" @click="editing = null">取消</button>
          <button type="button" class="btn btn-primary" :disabled="saving" @click="saveAnn">{{ saving ? '保存中…' : '保存' }}</button>
        </template>
      </Modal>
    </template>

    <!-- 站内信 -->
    <div v-else class="adm-two">
      <section class="adm-card">
        <h2>发送站内信</h2>
        <div class="adm-form">
          <div class="adm-field">
            <span>发送对象</span>
            <div class="chip-row">
              <button type="button" class="chip" :class="{ active: msgForm.broadcast }" @click="msgForm.broadcast = true">全体用户</button>
              <button type="button" class="chip" :class="{ active: !msgForm.broadcast }" @click="msgForm.broadcast = false">指定用户</button>
            </div>
          </div>
          <div v-if="!msgForm.broadcast" class="adm-field">
            <label class="adm-search">
              <AppIcon name="search" :size="15" />
              <input v-model="msgForm.q" type="search" placeholder="搜索用户" @input="searchUsers" />
            </label>
            <div v-if="pickedNames.length" class="chip-row" style="margin-top: 8px">
              <span v-for="(n, i) in pickedNames" :key="n + i" class="chip chip-static">{{ n }}</span>
            </div>
            <div class="adm-user-pick">
              <button v-for="u in users" :key="u.id" type="button" class="adm-user-pick-item" :class="{ active: msgForm.userIds.includes(u.id) }" @click="toggleUser(u.id)">
                {{ u.nickname }} <small>@{{ u.username }}</small>
              </button>
            </div>
          </div>
          <label class="adm-field"><span>标题</span><input v-model="msgForm.title" class="input" type="text" maxlength="60" /></label>
          <label class="adm-field"><span>内容</span><textarea v-model="msgForm.content" class="input" rows="5" maxlength="2000"></textarea></label>
        </div>
        <div class="settings-actions" style="justify-content: flex-end">
          <button type="button" class="btn btn-primary" :disabled="saving" @click="sendMsg"><AppIcon name="send" :size="15" /> {{ saving ? '发送中…' : '发送' }}</button>
        </div>
      </section>

      <section class="adm-card">
        <h2>已发送 <span class="muted-text">共 {{ msgTotal }} 条</span></h2>
        <div v-if="!msgs.length" class="adm-empty small">还没有发送过站内信</div>
        <div v-for="m in msgs" :key="m.id" class="adm-feed">
          <div class="adm-feed-main">
            <div class="adm-feed-head">
              <b>{{ m.title }}</b>
              <span class="adm-badge">{{ m.broadcast || !m.userId ? '全体广播' : '指定用户' }}</span>
              <span v-if="m.type === 'reply' || m.type === 'like'" class="adm-badge">互动</span>
              <span class="muted-text">{{ fmtDateTime(m.createdAt) }}</span>
            </div>
            <div class="adm-feed-text">{{ m.content }}</div>
            <div v-if="m.type !== 'reply' && m.type !== 'like'" class="adm-feed-actions">
              <span v-if="m.read !== undefined" class="muted-text" style="font-size: 12.5px">已读 {{ m.read }} 人</span>
              <button type="button" class="btn btn-danger btn-sm" @click="removeMsg(m)">撤回</button>
            </div>
          </div>
        </div>
      </section>
    </div>
  </div>
</template>
